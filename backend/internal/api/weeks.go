package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/nathanverse/nnn_jukebox/backend/internal/spotify"
)

// maxFound bounds the memory used to remember search results.
const maxFound = 2000

// foundTracks remembers what search returned, so a pick's details come from
// Spotify and not from the browser. It lives in memory: after a restart a member
// searches again.
type foundTracks struct {
	mu    sync.Mutex
	byURI map[string]spotify.Track
}

func (f *foundTracks) remember(tracks []spotify.Track) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.byURI == nil || len(f.byURI)+len(tracks) > maxFound {
		f.byURI = map[string]spotify.Track{}
	}
	for _, t := range tracks {
		f.byURI[t.URI] = t
	}
}

func (f *foundTracks) get(uri string) (spotify.Track, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.byURI[uri]
	return t, ok
}

type week struct {
	ID          int64  `json:"id"`
	Number      int    `json:"number"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartedAt   string `json:"startedAt"`
}

type pick struct {
	ID       int64  `json:"id"`
	URI      string `json:"uri"`
	Title    string `json:"title"`
	Artists  string `json:"artists"`
	Album    string `json:"album"`
	ImageURL string `json:"imageUrl,omitempty"`
	URL      string `json:"url"`
	PickedBy string `json:"pickedBy"`
	AddedAt  string `json:"addedAt"`
	Mine     bool   `json:"mine"`
}

// picksQuery takes the member's ID, then the week's. A week plays in this order.
const picksQuery = `SELECT p.id, p.track_uri, p.title, p.artists, p.album, coalesce(p.image_url, ''),
		m.display_name, p.added_at, m.id = ?
	FROM picks p JOIN members m ON m.id = p.member_id
	WHERE p.week_id = ? ORDER BY p.added_at, p.id`

func (s *server) weekPicks(ctx context.Context, m member, weekID int64) ([]pick, error) {
	rows, err := s.db.QueryContext(ctx, picksQuery, m.ID, weekID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	picks := []pick{}
	for rows.Next() {
		var p pick
		if err := rows.Scan(&p.ID, &p.URI, &p.Title, &p.Artists, &p.Album, &p.ImageURL, &p.PickedBy, &p.AddedAt, &p.Mine); err != nil {
			return nil, err
		}
		p.URL = "https://open.spotify.com/track/" + strings.TrimPrefix(p.URI, "spotify:track:")
		picks = append(picks, p)
	}
	return picks, rows.Err()
}

// Newest first. A week's number is its place in start order.
const weeksQuery = `SELECT id, row_number() OVER (ORDER BY started_at) AS number, title, description, started_at
	FROM weeks`

func (s *server) allWeeks(ctx context.Context) ([]week, error) {
	rows, err := s.db.QueryContext(ctx, weeksQuery+" ORDER BY started_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	weeks := []week{}
	for rows.Next() {
		var w week
		if err := rows.Scan(&w.ID, &w.Number, &w.Title, &w.Description, &w.StartedAt); err != nil {
			return nil, err
		}
		weeks = append(weeks, w)
	}
	return weeks, rows.Err()
}

func (s *server) listWeeks(w http.ResponseWriter, r *http.Request, _ member) {
	weeks, err := s.allWeeks(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"weeks": weeks})
}

func (s *server) getWeek(w http.ResponseWriter, r *http.Request, m member) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	var out struct {
		week
		Picks []pick `json:"picks"`
	}
	err = s.db.QueryRowContext(ctx, "SELECT * FROM ("+weeksQuery+") WHERE id = ?", id).
		Scan(&out.ID, &out.Number, &out.Title, &out.Description, &out.StartedAt)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	if out.Picks, err = s.weekPicks(ctx, m, id); err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, out)
}

// readWeek checks a host's title and description, answering itself when it cannot.
func readWeek(w http.ResponseWriter, r *http.Request, m member) (title, description string, ok bool) {
	if m.Role != "host" {
		fail(w, http.StatusForbidden, "hosts_only")
		return "", "", false
	}
	var in struct{ Title, Description string }
	if !read(w, r, &in) {
		return "", "", false
	}
	title, description = strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	if title == "" || utf8.RuneCountInString(title) > 80 || utf8.RuneCountInString(description) > 500 {
		fail(w, http.StatusBadRequest, "invalid_week")
		return "", "", false
	}
	return title, description, true
}

func (s *server) startWeek(w http.ResponseWriter, r *http.Request, m member) {
	title, description, ok := readWeek(w, r, m)
	if !ok {
		return
	}
	res, err := s.db.ExecContext(r.Context(),
		"INSERT INTO weeks (title, description, started_at, started_by) VALUES (?, ?, ?, ?)",
		title, description, dbTime(s.now()), m.ID)
	if err != nil {
		internal(w, err)
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusCreated, map[string]int64{"id": id})
}

const currentWeek = "(SELECT id FROM weeks ORDER BY started_at DESC LIMIT 1)"

func (s *server) editWeek(w http.ResponseWriter, r *http.Request, m member) {
	title, description, ok := readWeek(w, r, m)
	if !ok {
		return
	}
	res, err := s.db.ExecContext(r.Context(),
		"UPDATE weeks SET title = ?, description = ? WHERE id = "+currentWeek, title, description)
	if err != nil {
		internal(w, err)
		return
	}
	if n, err := res.RowsAffected(); err != nil {
		internal(w, err)
		return
	} else if n == 0 {
		fail(w, http.StatusConflict, "no_week")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// deleteWeek removes any week and its songs for good. Deleting the current week
// makes the one before it current again.
func (s *server) deleteWeek(w http.ResponseWriter, r *http.Request, m member) {
	if m.Role != "host" {
		fail(w, http.StatusForbidden, "hosts_only")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	for _, query := range []string{
		"DELETE FROM picks WHERE week_id = ?",
		"DELETE FROM week_images WHERE week_id = ?",
	} {
		if _, err := tx.ExecContext(ctx, query, id); err != nil {
			internal(w, err)
			return
		}
	}
	res, err := tx.ExecContext(ctx, "DELETE FROM weeks WHERE id = ?", id)
	if err != nil {
		internal(w, err)
		return
	}
	if n, err := res.RowsAffected(); err != nil {
		internal(w, err)
		return
	} else if n == 0 {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if err := tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) addPick(w http.ResponseWriter, r *http.Request, m member) {
	var in struct{ URI string }
	if !read(w, r, &in) {
		return
	}
	track, ok := s.found.get(in.URI)
	if !ok {
		fail(w, http.StatusGone, "search_again")
		return
	}
	// One transaction, so the week cannot change between the two statements.
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		internal(w, err)
		return
	}
	defer tx.Rollback()
	var weekID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM weeks ORDER BY started_at DESC LIMIT 1").Scan(&weekID)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusConflict, "no_week")
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO picks (week_id, member_id, track_uri, isrc, title, artists, album, image_url, duration_ms, added_at)
		 VALUES (?, ?, ?, nullif(?, ''), ?, ?, ?, nullif(?, ''), ?, ?)
		 ON CONFLICT (week_id, track_uri) DO NOTHING`,
		weekID, m.ID, track.URI, track.ISRC, track.Title, track.Artists, track.Album, track.ImageURL,
		track.DurationMS, dbTime(s.now()))
	if err != nil {
		internal(w, err)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		internal(w, err)
		return
	}
	if n == 0 {
		fail(w, http.StatusConflict, "already_added")
		return
	}
	if err := tx.Commit(); err != nil {
		internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) removePick(w http.ResponseWriter, r *http.Request, m member) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	// Past weeks are history; a member removes only their own picks.
	res, err := s.db.ExecContext(r.Context(),
		"DELETE FROM picks WHERE id = ? AND week_id = "+currentWeek+" AND (member_id = ? OR ?)",
		id, m.ID, m.Role == "host")
	if err != nil {
		internal(w, err)
		return
	}
	if n, err := res.RowsAffected(); err != nil {
		internal(w, err)
		return
	} else if n == 0 {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
