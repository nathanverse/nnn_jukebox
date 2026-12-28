package api

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/nathanverse/nnn_jukebox/backend/internal/spotify"
)

const (
	stateLife    = 10 * time.Minute
	maxQueryRune = 100
)

var errNotConnected = errors.New("spotify is not connected")

// spotifyLink holds the app's connection to the one Spotify account.
type spotifyLink struct {
	client spotify.Client
	aead   cipher.AEAD // encrypts the refresh token at rest

	mu            sync.Mutex // guards the fields below and every change to the stored row
	states        map[string]pendingConnect
	access        string
	accessExpires time.Time
}

type pendingConnect struct {
	member  int64
	expires time.Time
}

// newSpotifyLink returns nil when the Spotify app is not configured.
func newSpotifyLink(client spotify.Client, secret []byte) *spotifyLink {
	if client.ID == "" || client.Secret == "" || client.RedirectURI == "" {
		return nil
	}
	// A separate key, so the token signing secret is never used to encrypt.
	key, err := hkdf.Key(sha256.New, secret, nil, "spotify refresh token", 32)
	if err != nil {
		panic(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return &spotifyLink{client: client, aead: aead, states: map[string]pendingConnect{}}
}

// hostWithSpotify answers itself when the member may not manage Spotify or it
// is not configured.
func (s *server) hostWithSpotify(w http.ResponseWriter, m member) bool {
	if m.Role != "host" {
		fail(w, http.StatusForbidden, "hosts_only")
		return false
	}
	if s.spotify == nil {
		fail(w, http.StatusServiceUnavailable, "spotify_not_configured")
		return false
	}
	return true
}

func (s *server) spotifyStatus(w http.ResponseWriter, r *http.Request, m member) {
	if m.Role != "host" {
		fail(w, http.StatusForbidden, "hosts_only")
		return
	}
	out := struct {
		Configured bool   `json:"configured"`
		Connected  bool   `json:"connected"`
		ExpiresAt  string `json:"expiresAt,omitempty"`
	}{Configured: s.spotify != nil}
	if out.Configured {
		_, expires, err := s.storedToken(r.Context())
		if err != nil && !errors.Is(err, errNotConnected) {
			internal(w, err)
			return
		}
		out.Connected = err == nil
		out.ExpiresAt = expires
	}
	reply(w, http.StatusOK, out)
}

// storedToken returns the refresh token and its expiry. It returns
// errNotConnected, with the expiry if there is one, when there is no usable
// token.
func (s *server) storedToken(ctx context.Context) (token, expires string, err error) {
	var sealed []byte
	err = s.db.QueryRowContext(ctx,
		"SELECT refresh_token_encrypted, expires_at FROM spotify_connection WHERE id = 1").
		Scan(&sealed, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", errNotConnected
	}
	if err != nil {
		return "", "", err
	}
	if expires <= dbTime(s.now()) {
		return "", expires, errNotConnected
	}
	plain, err := s.spotify.aead.Open(nil, nil, sealed, nil)
	if err != nil {
		// The key changed; only connecting again helps.
		log.Printf("spotify: the stored token cannot be decrypted")
		return "", "", errNotConnected
	}
	return string(plain), expires, nil
}

func (s *server) spotifyConnect(w http.ResponseWriter, _ *http.Request, m member) {
	if !s.hostWithSpotify(w, m) {
		return
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		internal(w, err)
		return
	}
	state := base64.RawURLEncoding.EncodeToString(raw)
	link := s.spotify
	link.mu.Lock()
	defer link.mu.Unlock()
	now := s.now()
	for old, p := range link.states {
		// One pending attempt per host keeps the map small.
		if p.member == m.ID || !now.Before(p.expires) {
			delete(link.states, old)
		}
	}
	link.states[state] = pendingConnect{m.ID, now.Add(stateLife)}
	reply(w, http.StatusOK, map[string]string{"url": link.client.AuthorizeURL(state)})
}

func (s *server) spotifyCallback(w http.ResponseWriter, r *http.Request, m member) {
	if !s.hostWithSpotify(w, m) {
		return
	}
	var in struct{ Code, State string }
	if !read(w, r, &in) {
		return
	}
	link := s.spotify
	link.mu.Lock()
	defer link.mu.Unlock()
	p, ok := link.states[in.State]
	if !ok || p.member != m.ID || !s.now().Before(p.expires) {
		fail(w, http.StatusBadRequest, "spotify_state")
		return
	}
	delete(link.states, in.State)

	token, err := link.client.Exchange(r.Context(), in.Code)
	if err != nil {
		log.Printf("spotify: connect: %v", err)
		fail(w, http.StatusBadGateway, "spotify_failed")
		return
	}
	now := s.now()
	// Spotify ends a refresh token 6 months after consent (spec 6.3).
	expires := dbTime(now.AddDate(0, 6, 0))
	if _, err := s.db.ExecContext(r.Context(),
		`INSERT INTO spotify_connection (id, refresh_token_encrypted, authorized_at, expires_at)
		 VALUES (1, ?, ?, ?)
		 ON CONFLICT (id) DO UPDATE SET
		   refresh_token_encrypted = excluded.refresh_token_encrypted,
		   authorized_at = excluded.authorized_at, expires_at = excluded.expires_at`,
		link.seal(token.Refresh), dbTime(now), expires); err != nil {
		internal(w, err)
		return
	}
	link.access, link.accessExpires = token.Access, now.Add(token.ExpiresIn)
	reply(w, http.StatusOK, map[string]string{"expiresAt": expires})
}

func (l *spotifyLink) seal(token string) []byte {
	return l.aead.Seal(nil, nil, []byte(token), nil)
}

// accessToken returns a working Spotify access token. refused is a token Spotify
// just rejected, or "".
func (s *server) accessToken(ctx context.Context, refused string) (string, error) {
	link := s.spotify
	link.mu.Lock()
	defer link.mu.Unlock()
	if link.access != "" && link.access != refused && s.now().Add(time.Minute).Before(link.accessExpires) {
		return link.access, nil
	}
	refresh, _, err := s.storedToken(ctx)
	if err != nil {
		return "", err
	}
	// Not cancelled with the caller: a rotated token must still be stored.
	ctx = context.WithoutCancel(ctx)
	token, err := link.client.Refresh(ctx, refresh)
	if errors.Is(err, spotify.ErrInvalidGrant) {
		link.access = ""
		// The row stays, marked as expired now (authorized_at is earlier).
		if _, err := s.db.ExecContext(ctx,
			"UPDATE spotify_connection SET expires_at = max(?, strftime('%Y-%m-%dT%H:%M:%fZ', authorized_at, '+0.001 seconds')) WHERE id = 1",
			dbTime(s.now())); err != nil {
			return "", err
		}
		return "", errNotConnected
	}
	if err != nil {
		return "", err
	}
	if token.Refresh != "" && token.Refresh != refresh {
		if _, err := s.db.ExecContext(ctx,
			"UPDATE spotify_connection SET refresh_token_encrypted = ? WHERE id = 1",
			link.seal(token.Refresh)); err != nil {
			return "", err
		}
	}
	link.access, link.accessExpires = token.Access, s.now().Add(token.ExpiresIn)
	return link.access, nil
}

func (s *server) search(w http.ResponseWriter, r *http.Request, m member) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" || utf8.RuneCountInString(query) > maxQueryRune {
		fail(w, http.StatusBadRequest, "invalid_query")
		return
	}
	if s.spotify == nil {
		fail(w, http.StatusServiceUnavailable, "spotify_not_configured")
		return
	}
	if !s.searches.allow(strconv.FormatInt(m.ID, 10)) {
		fail(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	tracks, err := s.searchSpotify(r.Context(), query)
	if err != nil {
		failSpotify(w, "search", err)
		return
	}
	s.found.remember(tracks)
	reply(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (s *server) searchSpotify(ctx context.Context, query string) (tracks []spotify.Track, err error) {
	err = s.withAccess(ctx, func(token string) error {
		tracks, err = s.spotify.client.Search(ctx, token, query)
		return err
	})
	return tracks, err
}

// withAccess runs call with an access token, once more with a new one if
// Spotify refuses the first.
func (s *server) withAccess(ctx context.Context, call func(token string) error) error {
	token, err := s.accessToken(ctx, "")
	if err != nil {
		return err
	}
	if err = call(token); !errors.Is(err, spotify.ErrUnauthorized) {
		return err
	}
	if token, err = s.accessToken(ctx, token); err != nil {
		return err
	}
	return call(token)
}

// failSpotify answers for an error from withAccess.
func failSpotify(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, errNotConnected):
		fail(w, http.StatusServiceUnavailable, "spotify_not_connected")
	case errors.Is(err, spotify.ErrBusy):
		fail(w, http.StatusServiceUnavailable, "spotify_busy")
	case errors.Is(err, spotify.ErrNoDevice):
		fail(w, http.StatusConflict, "no_device")
	case errors.Is(err, spotify.ErrRefused):
		fail(w, http.StatusConflict, "spotify_refused")
	default:
		log.Printf("%s: %v", action, err)
		fail(w, http.StatusBadGateway, "spotify_failed")
	}
}
