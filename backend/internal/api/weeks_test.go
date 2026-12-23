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

func TestDeleteWeek(t *testing.T) {
	a, _ := withSpotify(t)
	host := a.hostToken()
	a.connect(host)
	member := a.want(a.register(a.invite("{}"), "linh"), 201, "").body["accessToken"].(string)
	a.want(a.call("GET", "/search?q=song", member, ""), 200, "")
	for _, title := range []string{"Rain", "Covers", "Loud"} {
		a.want(a.call("POST", "/weeks", host, `{"title":"`+title+`"}`), 201, "")
		a.want(a.call("POST", "/picks", member, `{"uri":"spotify:track:original"}`), 204, "")
		a.now = a.now.Add(time.Minute)
	}
	remove := func(token, week string) result {
		return a.call("POST", "/weeks/"+week+"/delete", token, "{}")
	}
	titles := func() string {
		out := ""
		for _, w := range a.want(a.call("GET", "/weeks", member, ""), 200, "").body["weeks"].([]any) {
			out += w.(map[string]any)["title"].(string) + " "
		}
		return out
	}

	a.want(remove(member, "2"), 403, "hosts_only")
	a.want(remove(host, "99"), 404, "not_found")
	a.want(remove(host, "x"), 404, "not_found")
	if got := titles(); got != "Loud Covers Rain " {
		t.Fatalf("refused deletes must change nothing: %q", got)
	}

	// A past week goes with its songs; the others keep theirs.
	a.want(remove(host, "2"), 204, "")
	a.want(a.call("GET", "/weeks/2", member, ""), 404, "not_found")
	a.want(remove(host, "2"), 404, "not_found")
	if got := titles(); got != "Loud Rain " {
		t.Fatalf("weeks: %q", got)
	}

	// Without the current week, the one before it is current and can be edited.
	a.want(remove(host, "3"), 204, "")
	a.want(a.call("POST", "/weeks/current", host, `{"title":"Rain again"}`), 204, "")
	week := a.want(a.call("GET", "/weeks/1", member, ""), 200, "").body
	if week["title"] != "Rain again" || len(week["picks"].([]any)) != 1 {
		t.Fatalf("week: %v", week)
	}

	a.want(remove(host, "1"), 204, "")
	if got := titles(); got != "" {
		t.Fatalf("weeks: %q", got)
	}
}
