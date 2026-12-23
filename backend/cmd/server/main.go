// Command server is the jukebox backend.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/db"
)

// version is set at build time: -ldflags "-X main.version=api-vX.Y.Z".
var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	path := os.Getenv("DB_PATH")
	if path == "" {
		return errors.New("DB_PATH is not set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, path)
	if err != nil {
		return err
	}
	defer conn.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           routes(conn),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("starting version=%s listening on %s", version, addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

func routes(conn *sql.DB) http.Handler {
	mux := http.NewServeMux()

	// The deploy and migration scripts rely on this: it must fail without a
	// usable database.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		var id int
		if err := conn.QueryRowContext(r.Context(), "SELECT id FROM jukebox_state").Scan(&id); err != nil {
			log.Printf("healthz: %v", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(version))
	})

	return mux
}
