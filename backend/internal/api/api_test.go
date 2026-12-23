package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nathanverse/nnn_jukebox/backend/db"
)

const origin = "https://web.example"

type app struct {
	t    *testing.T
	db   *sql.DB
	h    http.Handler
	now  time.Time
	from int // gives each request its own address, so the limiter stays out of the way
}

func newApp(t *testing.T) *app {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "jukebox.db")
	fsys, err := db.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Up(ctx, path, fsys); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := EnsureHost(ctx, conn, "boss", "host-password"); err != nil {
		t.Fatal(err)
	}
	a := &app{t: t, db: conn, now: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)}
	a.h = New(Config{
		DB: conn, JWTSecret: []byte(strings.Repeat("s", 32)), AllowedOrigin: origin,
		Version: "test", Now: func() time.Time { return a.now },
	})
	return a
}

type result struct {
	code int
	body map[string]any
}

func (a *app) call(method, path, token, body string) result {
	a.from++
	return a.callFrom(fmt.Sprintf("client-%d", a.from), method, path, token, body)
}

func (a *app) callFrom(addr, method, path, token, body string) result {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Forwarded-For", addr)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	res := result{code: w.Code}
	json.Unmarshal(w.Body.Bytes(), &res.body)
	return res
}

func (a *app) want(res result, code int, errCode string) result {
	a.t.Helper()
	got, _ := res.body["error"].(string)
	if res.code != code || got != errCode {
		a.t.Fatalf("got %d %q, want %d %q", res.code, got, code, errCode)
	}
	return res
}

func (a *app) login(username, password string) result {
	return a.call("POST", "/auth/login", "", `{"username":"`+username+`","password":"`+password+`"}`)
}

func (a *app) hostToken() string {
	a.t.Helper()
	return a.want(a.login("boss", "host-password"), 200, "").body["accessToken"].(string)
}

func (a *app) invite(body string) string {
	a.t.Helper()
	return a.want(a.call("POST", "/invites", a.hostToken(), body), 201, "").body["token"].(string)
}

func (a *app) register(token, username string) result {
	return a.call("POST", "/auth/register", "",
		`{"token":"`+token+`","username":"`+username+`","password":"long-enough","displayName":" Linh "}`)
}

func (a *app) members() (n int) {
	a.db.QueryRow("SELECT count(*) FROM members").Scan(&n)
	return n
}

func TestLoginAndTokens(t *testing.T) {
	a := newApp(t)
	a.want(a.login("boss", "wrong-password"), 401, "wrong_login")
	a.want(a.login("nobody", "host-password"), 401, "wrong_login")
	in := a.want(a.login("BOSS", "host-password"), 200, "")
	access, refresh := in.body["accessToken"].(string), in.body["refreshToken"].(string)

	me := a.want(a.call("GET", "/auth/me", access, ""), 200, "")
	if me.body["role"] != "host" {
		t.Errorf("role = %v", me.body["role"])
	}
	a.want(a.call("GET", "/auth/me", "", ""), 401, "not_signed_in")
	a.want(a.call("GET", "/auth/me", refresh, ""), 401, "not_signed_in")
	a.want(a.call("POST", "/auth/refresh", "", `{"refreshToken":"`+access+`"}`), 401, "not_signed_in")

	a.now = a.now.Add(16 * time.Minute)
	a.want(a.call("GET", "/auth/me", access, ""), 401, "not_signed_in")
	fresh := a.want(a.call("POST", "/auth/refresh", "", `{"refreshToken":"`+refresh+`"}`), 200, "")
	a.want(a.call("GET", "/auth/me", fresh.body["accessToken"].(string), ""), 200, "")

	a.now = a.now.Add(30 * 24 * time.Hour)
	a.want(a.call("POST", "/auth/refresh", "", `{"refreshToken":"`+refresh+`"}`), 401, "not_signed_in")
}

func TestRegisterOnce(t *testing.T) {
	a := newApp(t)
	link := a.invite(`{}`)
	if res := a.call("POST", "/invites/check", "", `{"token":"`+link+`"}`); res.code != 204 {
		t.Fatalf("check = %d", res.code)
	}
	a.want(a.register(link, "no"), 400, "invalid_username")
	a.want(a.register(link, "Boss"), 409, "username_taken")
	in := a.want(a.register(link, "linh"), 201, "")

	a.want(a.register(link, "minh"), 410, "invite_unusable")
	a.want(a.call("POST", "/invites/check", "", `{"token":"`+link+`"}`), 410, "invite_unusable")
	a.want(a.login("linh", "long-enough"), 200, "")
	a.want(a.call("POST", "/invites", in.body["accessToken"].(string), `{}`), 403, "hosts_only")

	var stored, hash string
	a.db.QueryRow("SELECT token_hash FROM invites").Scan(&stored)
	a.db.QueryRow("SELECT password_hash FROM members WHERE username = 'linh'").Scan(&hash)
	if stored == link || strings.Contains(hash, "long-enough") {
		t.Error("stored a raw token or password")
	}
}

func TestInviteExpiry(t *testing.T) {
	a := newApp(t)
	short, long := a.invite(`{}`), a.invite(`{"expiresInMinutes":60}`)
	a.now = a.now.Add(5 * time.Minute)
	a.want(a.register(short, "linh"), 410, "invite_unusable")
	a.want(a.register("made-up", "linh"), 410, "invite_unusable")
	if a.members() != 1 {
		t.Fatalf("members = %d, want only the host", a.members())
	}
	a.want(a.register(long, "linh"), 201, "")

	host := a.hostToken()
	for _, body := range []string{`{"expiresInMinutes":0}`, `{"expiresInMinutes":10081}`} {
		a.want(a.call("POST", "/invites", host, body), 400, "invalid_expiry")
	}
}

func TestTwoRegistrationsOnOneLink(t *testing.T) {
	a := newApp(t)
	link := a.invite(`{}`)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, name := range []string{"linh", "minh"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("POST", "/auth/register", strings.NewReader(
				`{"token":"`+link+`","username":"`+name+`","password":"long-enough","displayName":"x"}`))
			w := httptest.NewRecorder()
			a.h.ServeHTTP(w, r)
			codes[i] = w.Code
		}()
	}
	wg.Wait()
	if codes[0]+codes[1] != 201+410 || a.members() != 2 {
		t.Errorf("codes = %v, members = %d", codes, a.members())
	}
}

func TestFirstHostOnlyOnce(t *testing.T) {
	a := newApp(t)
	ctx := context.Background()
	// A restart with other values, or none, changes nothing.
	for _, v := range [][2]string{{"other", "other-password"}, {"", ""}} {
		if err := EnsureHost(ctx, a.db, v[0], v[1]); err != nil {
			t.Fatal(err)
		}
	}
	if a.members() != 1 {
		t.Errorf("members = %d", a.members())
	}
	a.db.Exec("DELETE FROM members")
	if err := EnsureHost(ctx, a.db, "boss", ""); err == nil {
		t.Error("created a host without a password")
	}
}

func TestRateLimit(t *testing.T) {
	a := newApp(t)
	for range 30 {
		a.callFrom("1.2.3.4", "POST", "/auth/login", "", `{}`)
	}
	a.want(a.callFrom("spoofed, 1.2.3.4", "POST", "/auth/login", "", `{}`), 429, "too_many_requests")
	a.now = a.now.Add(time.Minute)
	a.want(a.callFrom("1.2.3.4", "POST", "/auth/login", "", `{}`), 401, "wrong_login")
}

func TestHealthVersionAndCORS(t *testing.T) {
	a := newApp(t)
	for _, c := range []struct{ origin, allowed string }{{origin, origin}, {"https://evil.example", ""}} {
		r := httptest.NewRequest("OPTIONS", "/auth/login", nil)
		r.Header.Set("Origin", c.origin)
		w := httptest.NewRecorder()
		a.h.ServeHTTP(w, r)
		if got := w.Header().Get("Access-Control-Allow-Origin"); w.Code != 204 || got != c.allowed {
			t.Errorf("preflight from %s: %d %q", c.origin, w.Code, got)
		}
	}
	if res := a.call("GET", "/version", "", ""); res.code != 200 {
		t.Errorf("version = %d", res.code)
	}
	if res := a.call("GET", "/healthz", "", ""); res.code != 200 {
		t.Errorf("healthz = %d", res.code)
	}
	a.db.Close()
	if res := a.call("GET", "/healthz", "", ""); res.code != 503 {
		t.Errorf("healthz without a database = %d, want 503", res.code)
	}
}
