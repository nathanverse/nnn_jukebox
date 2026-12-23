// Command server is the jukebox backend.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/db"
	"github.com/nathanverse/nnn_jukebox/backend/internal/api"
	"github.com/nathanverse/nnn_jukebox/backend/internal/spotify"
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
	origin := os.Getenv("WEB_ORIGIN")
	if origin == "" {
		return errors.New("WEB_ORIGIN is not set")
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return errors.New("JWT_SECRET must be set to at least 32 characters")
	}

	// Optional: without these the server runs and Spotify is off.
	music := spotify.Client{
		ID:          os.Getenv("SPOTIFY_CLIENT_ID"),
		Secret:      os.Getenv("SPOTIFY_CLIENT_SECRET"),
		RedirectURI: os.Getenv("SPOTIFY_REDIRECT_URI"),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, path)
	if err != nil {
		return err
	}
	defer conn.Close()

	srv := &http.Server{
		Addr: addr,
		Handler: api.New(api.Config{
			DB: conn, JWTSecret: []byte(secret), AllowedOrigin: origin, Version: version,
			Spotify: music,
		}),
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
