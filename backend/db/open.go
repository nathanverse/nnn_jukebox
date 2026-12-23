package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
)

// dsn builds the connection string for the database file at path.
func dsn(path, extra string) string {
	u := url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}
	// Wait for another writer (the app or the migrator) instead of failing.
	u.RawQuery = "_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)" + extra
	return u.String()
}

// Open opens an existing, migrated database for the server. It never creates
// the file: a wrong path must fail, not start an empty database.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", dsn(path, "&mode=rw&_txlock=immediate"))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := checkWritable(ctx, conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("database %s: %w", path, err)
	}
	return conn, nil
}

// checkWritable writes and rolls back, which fails on a read-only file or
// directory and on a database that has not been migrated.
func checkWritable(ctx context.Context, conn *sql.DB) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE jukebox_state SET id = id WHERE id = 1")
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("jukebox_state has no row")
	}
	return nil
}
