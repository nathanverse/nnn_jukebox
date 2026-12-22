package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMigrationFiles(t *testing.T) {
	fsys, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	name := regexp.MustCompile(`^[0-9]{5}_[a-z0-9_]+\.sql$`)
	for _, e := range entries {
		if !name.MatchString(e.Name()) {
			t.Errorf("%s: name must look like 00002_add_weeks.sql", e.Name())
		}
		body, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		if !strings.Contains(text, "-- +goose Up") {
			t.Errorf("%s: missing -- +goose Up", e.Name())
		}
		for _, banned := range []string{"+goose Down", "+goose NO TRANSACTION"} {
			if strings.Contains(text, banned) {
				t.Errorf("%s: %q is not allowed", e.Name(), banned)
			}
		}
	}
}

func TestUpOnEmptyDatabase(t *testing.T) {
	fsys, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.db")

	first, err := Up(context.Background(), path, fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Applied) == 0 || first.Version == 0 {
		t.Fatalf("nothing applied: %+v", first)
	}

	second, err := Up(context.Background(), path, fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Applied) != 0 || second.Version != first.Version {
		t.Fatalf("second run changed the database: %+v", second)
	}
}

func TestFailedMigrationLeavesNoPartialChange(t *testing.T) {
	fsys := fstest.MapFS{
		"00001_ok.sql":     {Data: []byte("-- +goose Up\nCREATE TABLE a (id INTEGER);\n")},
		"00002_broken.sql": {Data: []byte("-- +goose Up\nCREATE TABLE b (id INTEGER);\nNOT SQL;\n")},
	}
	path := filepath.Join(t.TempDir(), "test.db")

	if _, err := Up(context.Background(), path, fsys); err == nil {
		t.Fatal("want an error from the broken migration")
	}

	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for table, want := range map[string]int{"a": 1, "b": 0} {
		var got int
		if err := conn.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = ?`, table).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("table %s: found %d, want %d", table, got, want)
		}
	}
}
