package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// migrated returns a fresh database with all migrations applied and foreign
// keys on, holding one host (id 1) and one week (id 1).
func migrated(t *testing.T) *sql.DB {
	t.Helper()
	fsys, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.db")
	if _, err := Up(context.Background(), path, fsys); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	for _, q := range []string{
		`INSERT INTO members (username, password_hash, display_name, role)
		 VALUES ('vu', '$2y$12$hash', 'Vu', 'host')`,
		`INSERT INTO weeks (title, started_by) VALUES ('Week 1', 1)`,
	} {
		if _, err := conn.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	return conn
}

func TestJukeboxStartsEnabledAndIdle(t *testing.T) {
	var rows, enabled int
	var status string
	err := migrated(t).QueryRow(`SELECT count(*), max(enabled), max(playback_status) FROM jukebox_state`).
		Scan(&rows, &enabled, &status)
	if err != nil {
		t.Fatal(err)
	}
	if rows != 1 || enabled != 1 || status != "idle" {
		t.Fatalf("got %d rows, enabled %d, status %q", rows, enabled, status)
	}
}

func TestConstraints(t *testing.T) {
	const (
		hashA = `'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'`
		later = `'2999-01-01T00:00:00.000Z'`
		pick  = `INSERT INTO picks (week_id, member_id, track_uri, title, artists, album, duration_ms)
			VALUES (1, 1, 'spotify:track:abc', 'T', 'A', 'L', 1000)`
		invite  = `INSERT INTO invites (token_hash, created_by, expires_at) VALUES (` + hashA + `, 1, ` + later + `)`
		reset   = `INSERT INTO password_resets (member_id, token_hash, created_by, expires_at) VALUES (1, ` + hashA + `, 1, ` + later + `)`
		spotify = `INSERT INTO spotify_connection (refresh_token_encrypted, authorized_at, expires_at)
			VALUES (x'01', '2026-01-01T00:00:00.000Z', ` + later + `)`
		playing = `UPDATE jukebox_state SET playback_status = 'playing', active_member_id = 1`
	)
	member := func(username, hash, role string) string {
		return `INSERT INTO members (username, password_hash, display_name, role)
			VALUES ('` + username + `', '` + hash + `', 'N', '` + role + `')`
	}

	// want is part of the error message, or "" when the last statement must work.
	tests := []struct {
		name  string
		stmts []string
		want  string
	}{
		{"second host", []string{member("linh", "$argon2id$v=19$x", "host")}, ""},
		{"username ignores case", []string{member("VU", "$2b$12$x", "member")}, "UNIQUE"},
		{"plain password", []string{member("linh", "secret", "member")}, "CHECK"},
		{"unknown role", []string{member("linh", "$2b$12$x", "admin")}, "CHECK"},
		{"other timestamp format", []string{`UPDATE members SET created_at = '2026-12-22 09:30:00'`}, "CHECK"},
		{"impossible date", []string{`UPDATE members SET created_at = '2026-02-30T00:00:00.000Z'`}, "CHECK"},
		{"invite", []string{invite}, ""},
		{"invite token not hashed", []string{strings.Replace(invite, hashA, `'raw-token'`, 1)}, "CHECK"},
		{"invite token reused", []string{invite, invite}, "UNIQUE"},
		{"invite used without member", []string{invite, `UPDATE invites SET used_at = ` + later}, "CHECK"},
		{"invite used and revoked", []string{invite,
			`UPDATE invites SET used_at = ` + later + `, used_by = 1, revoked_at = ` + later}, "CHECK"},
		{"reset link", []string{reset}, ""},
		{"reset for unknown member", []string{strings.Replace(reset, "VALUES (1,", "VALUES (9,", 1)}, "FOREIGN KEY"},
		{"week without title", []string{`INSERT INTO weeks (title, started_by) VALUES ('', 1)`}, "CHECK"},
		{"image for unknown week", []string{
			`INSERT INTO week_images (week_id, image_url, position) VALUES (9, 'u', 0)`}, "FOREIGN KEY"},
		{"same song twice in a week", []string{pick, pick}, "UNIQUE"},
		{"same song in another week", []string{pick,
			`INSERT INTO weeks (title, started_at, started_by) VALUES ('Week 2', ` + later + `, 1)`,
			strings.Replace(pick, "VALUES (1,", "VALUES (2,", 1)}, ""},
		{"not a track", []string{strings.Replace(pick, "spotify:track:abc", "spotify:album:abc", 1)}, "CHECK"},
		{"member with picks cannot be deleted", []string{pick, `DELETE FROM members`}, "FOREIGN KEY"},
		{"one Spotify connection", []string{spotify}, ""},
		{"second Spotify connection", []string{spotify, spotify}, "CHECK"},
		{"refresh token as text", []string{strings.Replace(spotify, "x'01'", "'token'", 1)}, "cannot store TEXT"},
		{"second jukebox row", []string{`INSERT INTO jukebox_state (id) VALUES (2)`}, "CHECK"},
		{"playing", []string{playing}, ""},
		{"paused", []string{playing,
			`UPDATE jukebox_state SET playback_status = 'paused', paused_at = ` + later}, ""},
		{"interrupted", []string{playing,
			`UPDATE jukebox_state SET playback_status = 'interrupted', active_member_id = NULL`}, ""},
		{"unknown status", []string{`UPDATE jukebox_state SET playback_status = 'stopped'`}, "CHECK"},
		{"playing without a member", []string{`UPDATE jukebox_state SET playback_status = 'playing'`}, "CHECK"},
		{"interrupted keeps a member", []string{playing,
			`UPDATE jukebox_state SET playback_status = 'interrupted'`}, "CHECK"},
		{"paused without a time", []string{playing,
			`UPDATE jukebox_state SET playback_status = 'paused'`}, "CHECK"},
		{"disable while idle", []string{`UPDATE jukebox_state SET enabled = 0`}, ""},
		{"disable while playing", []string{playing, `UPDATE jukebox_state SET enabled = 0`}, "CHECK"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn := migrated(t)
			last := len(tt.stmts) - 1
			for _, q := range tt.stmts[:last] {
				if _, err := conn.Exec(q); err != nil {
					t.Fatalf("setup %s: %v", q, err)
				}
			}
			_, err := conn.Exec(tt.stmts[last])
			switch {
			case tt.want == "" && err != nil:
				t.Fatalf("want success, got %v", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Fatalf("want %q error, got %v", tt.want, err)
			}
		})
	}
}
