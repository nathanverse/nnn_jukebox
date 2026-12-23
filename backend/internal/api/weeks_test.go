package api

import (
	"fmt"
	"testing"
	"time"
)

func TestWeeksAndPicks(t *testing.T) {
	a, _ := withSpotify(t)
	host := a.hostToken()
	a.connect(host)
	member := a.want(a.register(a.invite("{}"), "linh"), 201, "").body["accessToken"].(string)

	const song = `{"uri":"spotify:track:original"}`
	a.want(a.call("POST", "/picks", member, song), 410, "search_again")
	a.want(a.call("GET", "/search?q=song", member, ""), 200, "")
	a.want(a.call("POST", "/picks", member, song), 409, "no_week")
	a.want(a.call("POST", "/weeks/current", host, `{"title":"x"}`), 409, "no_week")

	a.want(a.call("POST", "/weeks", member, `{"title":"Rain"}`), 403, "hosts_only")
	a.want(a.call("POST", "/weeks", host, `{"title":"  "}`), 400, "invalid_week")
	a.want(a.call("POST", "/weeks", host, `{"title":"Rain","description":"Wet songs"}`), 201, "")

	a.want(a.call("POST", "/picks", member, song), 204, "")
	a.want(a.call("POST", "/picks", host, song), 409, "already_added")
	a.want(a.call("POST", "/picks", host, `{"uri":"spotify:track:other"}`), 204, "")

	picks := func(token string, week int) []any {
		return a.want(a.call("GET", fmt.Sprintf("/weeks/%d", week), token, ""), 200, "").body["picks"].([]any)
	}
	list := picks(member, 1)
	first, second := list[0].(map[string]any), list[1].(map[string]any)
	if first["pickedBy"] != "Linh" || first["mine"] != true || second["mine"] != false {
		t.Fatalf("picks: %v", list)
	}
	remove := func(token string, id any) result {
		return a.call("POST", fmt.Sprintf("/picks/%v/remove", id), token, "{}")
	}
	a.want(remove(member, second["id"]), 404, "not_found")
	a.want(remove(host, first["id"]), 204, "")

	// A new week makes the old one history.
	a.now = a.now.Add(time.Minute)
	a.want(a.call("POST", "/weeks", host, `{"title":"Covers"}`), 201, "")
	weeks := a.want(a.call("GET", "/weeks", member, ""), 200, "").body["weeks"].([]any)
	if newest := weeks[0].(map[string]any); len(weeks) != 2 || newest["title"] != "Covers" || newest["number"] != 2.0 {
		t.Fatalf("weeks: %v", weeks)
	}
	a.want(remove(host, second["id"]), 404, "not_found")
	if len(picks(member, 1)) != 1 || len(picks(member, 2)) != 0 {
		t.Fatal("past picks must stay, and the new week starts empty")
	}
	a.want(a.call("GET", "/weeks/99", member, ""), 404, "not_found")
}
