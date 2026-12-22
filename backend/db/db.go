// Package db holds the database migrations and applies them with goose.
package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"net/url"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // CGO-free SQLite driver
)

//go:embed migrations/*.sql
var embedded embed.FS

// Migrations returns the SQL files built into the binary.
func Migrations() (fs.FS, error) {
	return fs.Sub(embedded, "migrations")
}

// Result describes what one run did.
type Result struct {
	Applied []string // file names applied by this run, in order
	Version int64    // database version after the run
}

// Up applies the pending migrations in fsys to the SQLite database at path.
// Each file runs in its own transaction: if one fails, it leaves no change and
// the files applied before it stay applied.
func Up(ctx context.Context, path string, fsys fs.FS) (Result, error) {
	var res Result

	dsn := url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}
	// Wait for the running app instead of failing when it holds the write lock.
	dsn.RawQuery = "_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)"

	conn, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return res, fmt.Errorf("open database: %w", err)
	}
	defer conn.Close()

	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, fsys)
	if err != nil {
		return res, fmt.Errorf("load migrations: %w", err)
	}

	applied, err := provider.Up(ctx)
	if err != nil {
		return res, fmt.Errorf("apply migrations: %w", err)
	}
	for _, m := range applied {
		res.Applied = append(res.Applied, m.Source.Path)
	}

	res.Version, err = provider.GetDBVersion(ctx)
	if err != nil {
		return res, fmt.Errorf("read database version: %w", err)
	}
	return res, nil
}
