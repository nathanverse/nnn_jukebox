package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/internal/spotify"
)

// fakeSpotify answers the token and search endpoints.
type fakeSpotify struct {
	refreshes    int
	revoked      bool
	rejectAccess string
	searchStatus int
	playStatus   int
	played       []string // "device uri position" of each play
	repeatOff    int
}

func (f *fakeSpotify) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/api/token" {
		if id, secret, _ := r.BasicAuth(); id != "id" || secret != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.FormValue("grant_type") == "authorization_code" && r.FormValue("code") == "good-code":
			w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","expires_in":3600}`))
		case r.FormValue("grant_type") == "refresh_token" && !f.revoked:
			f.refreshes++
			w.Write([]byte(`{"access_token":"access-2","refresh_token":"refresh-2","expires_in":3600}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_grant"}`))
		}
		return
	}
	if f.searchStatus != 0 {
		w.WriteHeader(f.searchStatus)
		return
	}
	if r.Header.Get("Authorization") == "Bearer "+f.rejectAccess {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch r.URL.Path {
	case "/v1/me/player/play":
		if f.playStatus != 0 {
			w.WriteHeader(f.playStatus)
			return
		}
		var in struct {
			URIs       []string `json:"uris"`
			PositionMS int      `json:"position_ms"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		f.played = append(f.played, fmt.Sprintf("%s %s %d", r.FormValue("device_id"),
			strings.TrimPrefix(strings.Join(in.URIs, ","), "spotify:track:"), in.PositionMS))
		w.WriteHeader(http.StatusNoContent)
		return
	case "/v1/me/player/repeat":
		f.repeatOff++
		return
	}
	track := func(uri, isrc string, popularity int, playable bool) map[string]any {
		return map[string]any{
			"uri": uri, "name": uri, "duration_ms": 1000, "popularity": popularity, "is_playable": playable,
			"artists":      []map[string]string{{"name": "A"}, {"name": "B"}},
			"external_ids": map[string]string{"isrc": isrc},
		}
	}
	json.NewEncoder(w).Encode(map[string]any{"tracks": map[string]any{"items": []any{
		track("spotify:track:compilation", "X", 10, true),
		track("spotify:track:other", "", 0, true),
		track("spotify:track:original", "X", 90, true),
		track("spotify:track:blocked", "Y", 99, false),
		track("spotify:track:another", "", 0, true),
	}}})
}

// withSpotify rebuilds the app with a fake Spotify behind it.
func withSpotify(t *testing.T) (*app, *fakeSpotify) {
	a, fake := newApp(t), &fakeSpotify{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	a.h = New(Config{
		DB: a.db, JWTSecret: []byte(strings.Repeat("s", 32)), AllowedOrigin: origin,
		Now: func() time.Time { return a.now },
		Spotify: spotify.Client{
			ID: "id", Secret: "secret", RedirectURI: "https://web.example/spotify/callback",
			AccountsURL: srv.URL, APIURL: srv.URL,
		},
	})
	return a, fake
}

func (a *app) connect(token string) {
	a.t.Helper()
	res := a.call("POST", "/spotify/connect", token, "{}")
	consent, err := url.Parse(res.body["url"].(string))
	if err != nil {
		a.t.Fatal(err)
	}
	body := `{"code":"good-code","state":"` + consent.Query().Get("state") + `"}`
	if res := a.call("POST", "/spotify/callback", token, body); res.code != http.StatusOK {
		a.t.Fatalf("callback: %d %v", res.code, res.body)
	}
	if res := a.call("POST", "/spotify/callback", token, body); res.body["error"] != "spotify_state" {
		a.t.Fatalf("a state must work once: %v", res.body)
	}
}

func TestSpotifyConnectAndSearch(t *testing.T) {
	a, fake := withSpotify(t)
	host := a.hostToken()

	if res := a.call("GET", "/search?q=song", host, ""); res.body["error"] != "spotify_not_connected" {
		t.Fatalf("before connecting: %d %v", res.code, res.body)
	}
	a.connect(host)

	var sealed []byte
	if err := a.db.QueryRow("SELECT refresh_token_encrypted FROM spotify_connection").Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "refresh-1") {
		t.Fatal("the refresh token is stored in plain text")
	}
	if res := a.call("GET", "/spotify", host, ""); res.body["connected"] != true || res.body["expiresAt"] != "2027-06-23T10:00:00.000Z" {
		t.Fatalf("status: %v", res.body)
	}

	res := a.call("GET", "/search?q=song", host, "")
	var uris []string
	for _, track := range res.body["tracks"].([]any) {
		uris = append(uris, track.(map[string]any)["uri"].(string))
	}
	if got := strings.Join(uris, " "); got != "spotify:track:original spotify:track:other spotify:track:another" {
		t.Fatalf("search: %d %s", res.code, got)
	}

	// A refused access token is replaced and the search retried.
	fake.rejectAccess = "access-1"
	if res := a.call("GET", "/search?q=song", host, ""); res.code != http.StatusOK || fake.refreshes != 1 {
		t.Fatalf("retry: %d, %d refreshes", res.code, fake.refreshes)
	}

	fake.searchStatus = http.StatusTooManyRequests
	if res := a.call("GET", "/search?q=song", host, ""); res.body["error"] != "spotify_busy" {
		t.Fatalf("busy: %v", res.body)
	}
	fake.searchStatus = 0

	// Spotify ends the grant: the app asks for a new connection and stops trying.
	a.now = a.now.Add(2 * time.Hour)
	fake.revoked = true
	host = a.hostToken()
	for range 2 {
		if res := a.call("GET", "/search?q=song", host, ""); res.body["error"] != "spotify_not_connected" {
			t.Fatalf("revoked: %v", res.body)
		}
	}
	if res := a.call("GET", "/spotify", host, ""); res.body["connected"] != false {
		t.Fatalf("status after revoke: %v", res.body)
	}
}

func TestSpotifyIsHostOnly(t *testing.T) {
	a, _ := withSpotify(t)
	if _, err := a.db.Exec("UPDATE members SET role = 'member'"); err != nil {
		t.Fatal(err)
	}
	member := a.hostToken()
	for _, c := range [][2]string{{"GET", "/spotify"}, {"POST", "/spotify/connect"}, {"POST", "/spotify/callback"}} {
		if res := a.call(c[0], c[1], member, "{}"); res.code != http.StatusForbidden {
			t.Errorf("%s %s: %d", c[0], c[1], res.code)
		}
		if res := a.call(c[0], c[1], "", "{}"); res.code != http.StatusUnauthorized {
			t.Errorf("%s %s signed out: %d", c[0], c[1], res.code)
		}
	}
}

func TestSpotifyNotConfigured(t *testing.T) {
	a := newApp(t)
	host := a.hostToken()
	if res := a.call("GET", "/spotify", host, ""); res.body["configured"] != false {
		t.Fatalf("status: %v", res.body)
	}
	if res := a.call("GET", "/search?q=song", host, ""); res.body["error"] != "spotify_not_configured" {
		t.Fatalf("search: %v", res.body)
	}
}
