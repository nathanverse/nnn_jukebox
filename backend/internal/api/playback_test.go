package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestPlayback(t *testing.T) {
	a, fake := withSpotify(t)
	host := a.hostToken()
	member := a.want(a.register(a.invite("{}"), "linh"), 201, "").body["accessToken"].(string)
	play := func(token, device string, pick int) result {
		return a.call("POST", "/playback/play", token, fmt.Sprintf(`{"deviceId":%q,"pickId":%d}`, device, pick))
	}
	skip := func(token, device, song string) result {
		return a.call("POST", "/playback/skip", token, fmt.Sprintf(`{"deviceId":%q,"uri":"spotify:track:%s"}`, device, song))
	}
	report := func(token, device, song string, position int, paused bool) result {
		return a.call("POST", "/playback/report", token,
			fmt.Sprintf(`{"deviceId":%q,"uri":"spotify:track:%s","positionMs":%d,"paused":%t}`, device, song, position, paused))
	}
	add := func(song string) {
		t.Helper()
		a.want(a.call("POST", "/picks", member, `{"uri":"spotify:track:`+song+`"}`), 204, "")
		a.now = a.now.Add(time.Second)
	}
	lastPlayed := func(want string) {
		t.Helper()
		if len(fake.played) == 0 || fake.played[len(fake.played)-1] != want {
			t.Fatalf("played %q, want last %q", fake.played, want)
		}
	}
	state := func(token string) map[string]any {
		t.Helper()
		return a.want(a.call("GET", "/playback", token, ""), 200, "").body
	}

	a.want(a.call("GET", "/playback", "", ""), 401, "not_signed_in")
	a.want(a.call("POST", "/playback/token", "", "{}"), 401, "not_signed_in")
	a.want(a.call("POST", "/playback/token", member, "{}"), 503, "spotify_not_connected")
	a.connect(host)
	if got := a.want(a.call("POST", "/playback/token", member, "{}"), 200, "").body; len(got) != 1 || got["accessToken"] != "access-1" {
		t.Fatalf("token: %v", got)
	}

	// Without a week or songs there is nothing to play.
	a.want(play(member, "tab", 0), 409, "no_songs")
	a.want(a.call("GET", "/search?q=song", member, ""), 200, "")
	a.want(a.call("POST", "/weeks", host, `{"title":"Rain"}`), 201, "")
	a.want(play(member, "tab", 0), 409, "no_songs")
	add("original") // pick 1
	add("other")    // pick 2
	a.want(play(member, "", 0), 400, "bad_request")
	a.want(play(member, "tab", 99), 404, "not_found")

	// Nothing is recorded when Spotify cannot play.
	for status, code := range map[int]string{404: "no_device", 403: "spotify_refused", 429: "spotify_busy", 500: "spotify_failed"} {
		fake.playStatus = status
		if res := play(member, "tab", 0); res.body["error"] != code {
			t.Fatalf("spotify %d: %v", status, res.body)
		}
	}
	fake.playStatus = 0
	if got := state(host); got["status"] != "idle" {
		t.Fatalf("state: %v", got)
	}

	// Any song can be chosen; the list then continues by time added and wraps.
	a.want(play(member, "tab", 2), 200, "")
	lastPlayed("tab other 0")
	if fake.repeatOff != 1 {
		t.Fatal("the account's repeat setting must be off")
	}
	add("another") // pick 3, added while playing
	a.want(skip(member, "tab", "other"), 200, "")
	lastPlayed("tab another 0")
	plays := len(fake.played)
	a.want(skip(member, "tab", "other"), 200, "") // the same end again
	if len(fake.played) != plays {
		t.Fatal("a repeated skip must not skip twice")
	}
	a.want(skip(member, "tab", "another"), 200, "")
	lastPlayed("tab original 0")

	// Only the listener's page controls playback.
	a.want(play(host, "desk", 1), 409, "aux_taken")
	a.want(skip(host, "desk", "original"), 409, "not_listener")
	a.want(report(host, "desk", "original", 5, false), 409, "not_listener")
	a.want(skip(member, "old-tab", "original"), 409, "not_listener")
	got := state(host)
	if got["status"] != "playing" || got["listener"] != "Linh" || got["mine"] != false || got["song"].(map[string]any)["addedAt"] == "" {
		t.Fatalf("state: %v", got)
	}

	// A removed song is followed by the first.
	a.want(a.call("POST", "/picks/1/remove", member, "{}"), 204, "")
	a.want(skip(member, "tab", "original"), 200, "")
	lastPlayed("tab other 0")

	// A late report about the previous song changes nothing.
	a.want(report(member, "tab", "original", 900, true), 204, "")
	if got := state(member); got["status"] != "playing" || got["positionMs"] != 0.0 || got["mine"] != true {
		t.Fatalf("late report: %v", got)
	}

	// A closed tab frees the aux after 30 seconds, and the song resumes.
	a.want(report(member, "tab", "other", 700, false), 204, "")
	a.now = a.now.Add(29 * time.Second)
	a.want(play(host, "desk", 0), 409, "aux_taken")
	a.now = a.now.Add(2 * time.Second)
	if got := state(host); got["status"] != "idle" {
		t.Fatalf("after silence: %v", got)
	}
	a.want(play(host, "desk", 0), 200, "")
	lastPlayed("desk other 700")
	a.want(report(member, "tab", "other", 800, false), 409, "not_listener")

	// The same member may move to another tab at once.
	a.want(play(host, "desk-2", 0), 200, "")
	a.want(report(host, "desk", "other", 800, false), 409, "not_listener")

	// Five minutes of pause gives up the aux although the page still reports.
	for range 15 {
		a.want(report(host, "desk-2", "other", 800, true), 204, "")
		if got := state(member); got["status"] != "paused" {
			t.Fatalf("paused: %v", got)
		}
		a.now = a.now.Add(20 * time.Second)
	}
	host = a.hostToken()
	a.want(report(host, "desk-2", "other", 800, true), 409, "not_listener")
	a.want(play(member, "tab", 0), 200, "")
	lastPlayed("tab other 800")

	// A new week: old songs cannot be chosen and the new list takes over.
	a.want(a.call("POST", "/weeks", host, `{"title":"Covers"}`), 201, "")
	a.want(play(member, "tab", 2), 404, "not_found")
	a.want(skip(member, "tab", "other"), 409, "no_songs")
	add("original")
	a.want(skip(member, "tab", "other"), 200, "")
	lastPlayed("tab original 0")
	a.want(skip(member, "tab", "original"), 200, "") // the only song plays again
	lastPlayed("tab original 0")

	// A refused access token is replaced.
	fake.rejectAccess = "access-1"
	a.want(play(member, "tab", 0), http.StatusOK, "")
	if fake.refreshes != 1 {
		t.Fatalf("%d refreshes", fake.refreshes)
	}
}
