package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/internal/auth"
)

const (
	defaultInviteMinutes = 5
	maxInviteMinutes     = 7 * 24 * 60
)

// dbTime is the form the database's CHECK constraints require. It sorts in time
// order.
func dbTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *server) createInvite(w http.ResponseWriter, r *http.Request, m member) {
	if m.Role != "host" {
		fail(w, http.StatusForbidden, "hosts_only")
		return
	}
	var in struct{ ExpiresInMinutes *int }
	if !read(w, r, &in) {
		return
	}
	minutes := defaultInviteMinutes
	if in.ExpiresInMinutes != nil {
		minutes = *in.ExpiresInMinutes
	}
	if minutes < 1 || minutes > maxInviteMinutes {
		fail(w, http.StatusBadRequest, "invalid_expiry")
		return
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		internal(w, err)
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	expires := now.Add(time.Duration(minutes) * time.Minute)
	if _, err := s.db.ExecContext(r.Context(),
		"INSERT INTO invites (token_hash, created_by, created_at, expires_at) VALUES (?, ?, ?, ?)",
		tokenHash(token), m.ID, dbTime(now), dbTime(expires)); err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusCreated, map[string]string{"token": token, "expiresAt": dbTime(expires)})
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// openInvite returns the id of the unused, unexpired invite for token.
func (s *server) openInvite(ctx context.Context, q querier, token string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx,
		`SELECT id FROM invites
		 WHERE token_hash = ? AND used_at IS NULL AND revoked_at IS NULL AND expires_at > ?`,
		tokenHash(token), dbTime(s.now())).Scan(&id)
	return id, err
}

// inviteFailed answers for an error from openInvite.
func inviteFailed(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusGone, "invite_unusable")
		return
	}
	internal(w, err)
}

// checkInvite lets the register page show an error instead of a form.
func (s *server) checkInvite(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !read(w, r, &in) {
		return
	}
	if _, err := s.openInvite(r.Context(), s.db, in.Token); err != nil {
		inviteFailed(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token, Username, Password, DisplayName string }
	if !read(w, r, &in) {
		return
	}
	ctx := r.Context()
	// Checked first so a bad link never costs a password hash.
	if _, err := s.openInvite(ctx, s.db, in.Token); err != nil {
		inviteFailed(w, err)
		return
	}
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if code := validAccount(in.Username, in.Password, in.DisplayName); code != "" {
		fail(w, http.StatusBadRequest, code)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		internal(w, err)
		return
	}

	// The transaction takes the write lock at once, so of two registrations on
	// one link the second finds it used.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	invite, err := s.openInvite(ctx, tx, in.Token)
	if err != nil {
		inviteFailed(w, err)
		return
	}
	var taken int
	if err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM members WHERE username = ? COLLATE NOCASE", in.Username).Scan(&taken); err != nil {
		internal(w, err)
		return
	}
	if taken > 0 {
		fail(w, http.StatusConflict, "username_taken")
		return
	}
	m := member{Username: in.Username, DisplayName: in.DisplayName, Role: "member"}
	res, err := tx.ExecContext(ctx,
		"INSERT INTO members (username, password_hash, display_name) VALUES (?, ?, ?)",
		m.Username, hash, m.DisplayName)
	if err != nil {
		internal(w, err)
		return
	}
	if m.ID, err = res.LastInsertId(); err != nil {
		internal(w, err)
		return
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE invites SET used_at = ?, used_by = ? WHERE id = ?",
		dbTime(s.now()), m.ID, invite); err != nil {
		internal(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	s.signIn(w, http.StatusCreated, m)
}
