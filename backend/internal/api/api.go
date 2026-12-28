// Package api is the backend's HTTP interface.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/internal/auth"
	"github.com/nathanverse/nnn_jukebox/backend/internal/spotify"
)

// Config is what the handlers need.
type Config struct {
	DB            *sql.DB
	JWTSecret     []byte
	AllowedOrigin string // the web app's origin, for CORS
	Version       string
	Now           func() time.Time // nil means time.Now
	Spotify       spotify.Client   // left empty, Spotify is off
}

type server struct {
	db      *sql.DB
	tokens  auth.Tokens
	now     func() time.Time
	limiter *limiter
	// searches is per member.
	searches *limiter
	spotify  *spotifyLink // nil when not configured
	found    foundTracks
	// playback lets one play, skip or report run at a time, Spotify call included.
	playback sync.Mutex
}

// New returns the handler for every route.
func New(c Config) http.Handler {
	if c.Now == nil {
		c.Now = time.Now
	}
	s := &server{
		db:       c.DB,
		tokens:   auth.Tokens{Secret: c.JWTSecret, Now: c.Now},
		now:      c.Now,
		limiter:  newLimiter(30, time.Minute, c.Now),
		searches: newLimiter(60, time.Minute, c.Now),
		spotify:  newSpotifyLink(c.Spotify, c.JWTSecret),
	}
	mux := http.NewServeMux()

	// The deploy and migration scripts rely on this: it must fail without a
	// usable database.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		var id int
		if err := s.db.QueryRowContext(r.Context(), "SELECT id FROM jukebox_state").Scan(&id); err != nil {
			log.Printf("healthz: %v", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(c.Version))
	})

	mux.HandleFunc("POST /auth/login", s.limited(s.login))
	mux.HandleFunc("POST /auth/refresh", s.refresh)
	mux.HandleFunc("GET /auth/me", s.signedIn(s.me))
	mux.HandleFunc("POST /invites", s.signedIn(s.createInvite))
	mux.HandleFunc("POST /invites/check", s.limited(s.checkInvite))
	mux.HandleFunc("POST /auth/register", s.limited(s.register))
	mux.HandleFunc("GET /spotify", s.signedIn(s.spotifyStatus))
	mux.HandleFunc("POST /spotify/connect", s.signedIn(s.spotifyConnect))
	mux.HandleFunc("POST /spotify/callback", s.signedIn(s.spotifyCallback))
	mux.HandleFunc("GET /search", s.signedIn(s.search))
	mux.HandleFunc("GET /weeks", s.signedIn(s.listWeeks))
	mux.HandleFunc("POST /weeks", s.signedIn(s.startWeek))
	mux.HandleFunc("POST /weeks/current", s.signedIn(s.editWeek))
	mux.HandleFunc("GET /weeks/{id}", s.signedIn(s.getWeek))
	mux.HandleFunc("POST /weeks/{id}/delete", s.signedIn(s.deleteWeek))
	mux.HandleFunc("POST /picks", s.signedIn(s.addPick))
	mux.HandleFunc("POST /picks/{id}/remove", s.signedIn(s.removePick))
	mux.HandleFunc("GET /playback", s.signedIn(s.getPlayback))
	mux.HandleFunc("POST /playback/token", s.signedIn(s.playbackToken))
	mux.HandleFunc("POST /playback/play", s.signedIn(s.play))
	mux.HandleFunc("POST /playback/skip", s.signedIn(s.skip))
	mux.HandleFunc("POST /playback/report", s.signedIn(s.reportPlayback))

	return cors(c.AllowedOrigin, mux)
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if r.Header.Get("Origin") == origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type member struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

func (s *server) memberByID(ctx context.Context, id int64) (member, error) {
	m := member{ID: id}
	err := s.db.QueryRowContext(ctx,
		"SELECT username, display_name, role FROM members WHERE id = ?", id).
		Scan(&m.Username, &m.DisplayName, &m.Role)
	return m, err
}

// signedIn requires an access token and reads the member, role included, from
// the database.
func (s *server) signedIn(next func(http.ResponseWriter, *http.Request, member)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			fail(w, http.StatusUnauthorized, "not_signed_in")
			return
		}
		id, err := s.tokens.MemberID(auth.Access, token)
		if err != nil {
			fail(w, http.StatusUnauthorized, "not_signed_in")
			return
		}
		m, err := s.memberByID(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, http.StatusUnauthorized, "not_signed_in")
			return
		}
		if err != nil {
			internal(w, err)
			return
		}
		next(w, r, m)
	}
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// fail answers with a code the web app can turn into a message.
func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

func internal(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	fail(w, http.StatusInternalServerError, "internal")
}

// read decodes a small JSON body, answering 400 itself when it cannot.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(into); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}
