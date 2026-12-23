package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/nathanverse/nnn_jukebox/backend/db"
)

func migrated(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "jukebox.db")
	fsys, err := db.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Up(context.Background(), path, fsys); err != nil {
		t.Fatal(err)
	}
	return path
}

func get(h http.Handler, path string) (int, string) {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, w.Body.String()
}

func TestHealthAndVersion(t *testing.T) {
	conn, err := db.Open(context.Background(), migrated(t))
	if err != nil {
		t.Fatal(err)
	}
	h := routes(conn)

	if code, body := get(h, "/healthz"); code != 200 || body != "ok" {
		t.Errorf("healthz = %d %q", code, body)
	}
	if code, body := get(h, "/version"); code != 200 || body != version {
		t.Errorf("version = %d %q", code, body)
	}

	conn.Close()
	if code, _ := get(h, "/healthz"); code != http.StatusServiceUnavailable {
		t.Errorf("healthz without a database = %d, want 503", code)
	}
}

func TestOpenRefusesUnusableDatabase(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none.db")
	if _, err := db.Open(context.Background(), missing); err == nil {
		t.Error("opened a missing database")
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("created a database file")
	}

	empty := filepath.Join(t.TempDir(), "empty.db")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Open(context.Background(), empty); err == nil {
		t.Error("opened a database without migrations")
	}

	readOnly := migrated(t)
	if err := os.Chmod(readOnly, 0o400); err != nil {
		t.Fatal(err)
	}
	// Root ignores file permissions, so this only means something for others.
	if os.Geteuid() != 0 {
		if _, err := db.Open(context.Background(), readOnly); err == nil {
			t.Error("opened a read-only database")
		}
	}
}
