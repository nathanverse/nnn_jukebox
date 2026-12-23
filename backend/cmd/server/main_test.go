package main

import (
	"context"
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
