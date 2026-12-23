package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/nathanverse/nnn_jukebox/backend/internal/auth"
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)

// validAccount returns the error code for the first bad field, or "".
func validAccount(username, password, displayName string) string {
	switch {
	case !usernameRe.MatchString(username):
		return "invalid_username"
	case utf8.RuneCountInString(password) < 8 || len(password) > 128:
		return "invalid_password"
	case displayName == "" || utf8.RuneCountInString(displayName) > 50:
		return "invalid_display_name"
	}
	return ""
}

type session struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Member       member `json:"member"`
}

func (s *server) signIn(w http.ResponseWriter, status int, m member) {
	access, err := s.tokens.Issue(auth.Access, m.ID)
	if err != nil {
		internal(w, err)
		return
	}
	refresh, err := s.tokens.Issue(auth.Refresh, m.ID)
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, status, session{access, refresh, m})
}

// noMember is checked when a username is unknown, so that takes as long as a
// wrong password.
var noMember, _ = auth.HashPassword("no such member")

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if !read(w, r, &in) {
		return
	}
	var m member
	var hash string
	err := s.db.QueryRowContext(r.Context(),
		`SELECT id, username, display_name, role, password_hash
		 FROM members WHERE username = ? COLLATE NOCASE`, in.Username).
		Scan(&m.ID, &m.Username, &m.DisplayName, &m.Role, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		internal(w, err)
		return
	}
	found := err == nil
	if !found {
		hash = noMember
	}
	if !auth.CheckPassword(hash, in.Password) || !found {
		fail(w, http.StatusUnauthorized, "wrong_login")
		return
	}
	s.signIn(w, http.StatusOK, m)
}

func (s *server) refresh(w http.ResponseWriter, r *http.Request) {
	var in struct{ RefreshToken string }
	if !read(w, r, &in) {
		return
	}
	id, err := s.tokens.MemberID(auth.Refresh, in.RefreshToken)
	if err == nil {
		_, err = s.memberByID(r.Context(), id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			internal(w, err)
			return
		}
	}
	if err != nil {
		fail(w, http.StatusUnauthorized, "not_signed_in")
		return
	}
	access, err := s.tokens.Issue(auth.Access, id)
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"accessToken": access})
}

func (s *server) me(w http.ResponseWriter, _ *http.Request, m member) {
	reply(w, http.StatusOK, m)
}

// EnsureHost creates the first host from the configuration when there is none.
// Once a host exists, the values are ignored.
func EnsureHost(ctx context.Context, db *sql.DB, username, password string) error {
	var hosts int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM members WHERE role = 'host'").Scan(&hosts); err != nil {
		return err
	}
	if hosts > 0 {
		return nil
	}
	username = strings.TrimSpace(username)
	if code := validAccount(username, password, username); code != "" {
		return errors.New("no host exists and HOST_USERNAME or HOST_PASSWORD is not usable: " + code)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx,
		"INSERT INTO members (username, password_hash, display_name, role) VALUES (?, ?, ?, 'host')",
		username, hash, username)
	return err
}
