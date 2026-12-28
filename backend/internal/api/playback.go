package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"
)

// The listener's browser plays the music and reports here. The backend decides
// who may play and which song comes next (spec 5.4).
const (
	heartbeatLimit = 30 * time.Second // the page is gone after this silence
	pauseLimit     = 5 * time.Minute  // a paused listener gives up the aux
	maxDeviceID    = 200
)

// jukebox is the stored playback state.
type jukebox struct {
	status, listener, device, uri string
	memberID, positionMS          int64
	pausedAt, heartbeat           string
}

func (s *server) jukebox(ctx context.Context) (j jukebox, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT j.playback_status, coalesce(m.display_name, ''), coalesce(j.device_id, ''), coalesce(j.current_track_uri, ''),
			coalesce(j.active_member_id, 0), coalesce(j.last_position_ms, 0), coalesce(j.paused_at, ''), coalesce(j.last_heartbeat_at, '')
		 FROM jukebox_state j LEFT JOIN members m ON m.id = j.active_member_id`).
		Scan(&j.status, &j.listener, &j.device, &j.uri, &j.memberID, &j.positionMS, &j.pausedAt, &j.heartbeat)
	return j, err
}

// givenUp says whether the listener paused for too long.
func (j jukebox) givenUp(now time.Time) bool {
	return j.status == "paused" && j.pausedAt <= dbTime(now.Add(-pauseLimit))
}

// taken says whether someone holds the aux.
func (j jukebox) taken(now time.Time) bool {
	return j.memberID != 0 && !j.givenUp(now) && j.heartbeat > dbTime(now.Add(-heartbeatLimit))
}

// heldBy says whether this page is the listener. A page that was silent for a
// while, such as a sleeping laptop, stays the listener until someone else plays.
func (j jukebox) heldBy(m member, device string, now time.Time) bool {
	return j.memberID == m.ID && j.device == device && !j.givenUp(now)
}

type playbackView struct {
	Status     string `json:"status"` // idle, playing or paused
	Listener   string `json:"listener,omitempty"`
	Mine       bool   `json:"mine"`
	Song       *pick  `json:"song,omitempty"` // absent when it was removed
	PositionMS int64  `json:"positionMs"`
}

// currentPicks returns the current week's songs in playing order.
func (s *server) currentPicks(ctx context.Context, m member) ([]pick, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, "SELECT id FROM weeks ORDER BY started_at DESC LIMIT 1").Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.weekPicks(ctx, m, id)
}

func (s *server) replyPlayback(w http.ResponseWriter, r *http.Request, m member) {
	j, err := s.jukebox(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	out := playbackView{Status: "idle", PositionMS: j.positionMS}
	if j.taken(s.now()) {
		out.Status, out.Listener, out.Mine = j.status, j.listener, j.memberID == m.ID
	}
	picks, err := s.currentPicks(r.Context(), m)
	if err != nil {
		internal(w, err)
		return
	}
	if at := indexOf(picks, j.uri); at >= 0 {
		out.Song = &picks[at]
	}
	reply(w, http.StatusOK, out)
}

func indexOf(picks []pick, uri string) int {
	return slices.IndexFunc(picks, func(p pick) bool { return p.URI == uri })
}

func (s *server) getPlayback(w http.ResponseWriter, r *http.Request, m member) {
	s.replyPlayback(w, r, m)
}

// playbackToken gives the page's player its short-lived Spotify access token.
func (s *server) playbackToken(w http.ResponseWriter, r *http.Request, _ member) {
	if s.spotify == nil {
		fail(w, http.StatusServiceUnavailable, "spotify_not_configured")
		return
	}
	token, err := s.accessToken(r.Context(), "")
	if err != nil {
		failSpotify(w, "playback token", err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"accessToken": token})
}

// readDevice decodes a request from a player page, answering itself when it cannot.
func (s *server) readDevice(w http.ResponseWriter, r *http.Request, into any, device *string) bool {
	if s.spotify == nil {
		fail(w, http.StatusServiceUnavailable, "spotify_not_configured")
		return false
	}
	if !read(w, r, into) {
		return false
	}
	if *device == "" || len(*device) > maxDeviceID {
		fail(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}

// play starts the chosen song, or without one resumes the last song, or starts
// the first.
func (s *server) play(w http.ResponseWriter, r *http.Request, m member) {
	var in struct {
		DeviceID string
		PickID   int64
	}
	if !s.readDevice(w, r, &in, &in.DeviceID) {
		return
	}
	s.playback.Lock()
	defer s.playback.Unlock()
	j, err := s.jukebox(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	// The same member may move to another tab; that is also what a reload does.
	if j.taken(s.now()) && j.memberID != m.ID {
		fail(w, http.StatusConflict, "aux_taken")
		return
	}
	picks, err := s.currentPicks(r.Context(), m)
	if err != nil {
		internal(w, err)
		return
	}
	at, position := 0, int64(0)
	if in.PickID != 0 {
		at = slices.IndexFunc(picks, func(p pick) bool { return p.ID == in.PickID })
		if at < 0 {
			fail(w, http.StatusNotFound, "not_found")
			return
		}
	} else if last := indexOf(picks, j.uri); last >= 0 {
		at, position = last, j.positionMS
	}
	if s.start(w, r, m, in.DeviceID, picks, at, position) {
		if err := s.withAccess(r.Context(), func(token string) error {
			return s.spotify.client.RepeatOff(r.Context(), token, in.DeviceID)
		}); err != nil {
			log.Printf("repeat off: %v", err)
		}
		s.replyPlayback(w, r, m)
	}
}

// skip plays the song after uri. It does nothing when uri is no longer the
// current song, so a page may report the same end twice.
func (s *server) skip(w http.ResponseWriter, r *http.Request, m member) {
	var in struct{ DeviceID, URI string }
	if !s.readDevice(w, r, &in, &in.DeviceID) {
		return
	}
	s.playback.Lock()
	defer s.playback.Unlock()
	j, err := s.jukebox(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	if !j.heldBy(m, in.DeviceID, s.now()) {
		fail(w, http.StatusConflict, "not_listener")
		return
	}
	if j.uri == in.URI {
		picks, err := s.currentPicks(r.Context(), m)
		if err != nil {
			internal(w, err)
			return
		}
		// A removed song is at -1, so the first song follows it.
		next := indexOf(picks, j.uri) + 1
		if next == len(picks) {
			next = 0
		}
		if !s.start(w, r, m, in.DeviceID, picks, next, 0) {
			return
		}
	}
	s.replyPlayback(w, r, m)
}

// start plays picks[at] on the device and records it, answering itself when it
// cannot.
func (s *server) start(w http.ResponseWriter, r *http.Request, m member, device string, picks []pick, at int, position int64) bool {
	if len(picks) == 0 {
		fail(w, http.StatusConflict, "no_songs")
		return false
	}
	// Not cancelled with the caller: Spotify and the database must agree.
	ctx := context.WithoutCancel(r.Context())
	uri := picks[at].URI
	if err := s.withAccess(ctx, func(token string) error {
		return s.spotify.client.Play(ctx, token, device, uri, position)
	}); err != nil {
		failSpotify(w, "play", err)
		return false
	}
	now := dbTime(s.now())
	if _, err := s.db.ExecContext(ctx,
		`UPDATE jukebox_state SET playback_status = 'playing', active_member_id = ?, device_id = ?, current_track_uri = ?,
			last_position_ms = ?, next_track_uri = NULL, paused_at = NULL, last_heartbeat_at = ?, updated_at = ?`,
		m.ID, device, uri, position, now, now); err != nil {
		internal(w, err)
		return false
	}
	return true
}

// reportPlayback is the listener page's heartbeat.
func (s *server) reportPlayback(w http.ResponseWriter, r *http.Request, m member) {
	var in struct {
		DeviceID, URI string
		PositionMS    int64
		Paused        bool
	}
	if !s.readDevice(w, r, &in, &in.DeviceID) {
		return
	}
	s.playback.Lock()
	defer s.playback.Unlock()
	j, err := s.jukebox(r.Context())
	if err != nil {
		internal(w, err)
		return
	}
	if !j.heldBy(m, in.DeviceID, s.now()) {
		fail(w, http.StatusConflict, "not_listener")
		return
	}
	if in.URI != j.uri {
		// Sent before the song changed: only a sign of life.
		in.PositionMS, in.Paused = j.positionMS, j.status == "paused"
	}
	now := dbTime(s.now())
	if _, err := s.db.ExecContext(r.Context(),
		`UPDATE jukebox_state SET playback_status = iif(?1, 'paused', 'playing'), paused_at = iif(?1, coalesce(paused_at, ?2), NULL),
			last_position_ms = max(?3, 0), last_heartbeat_at = ?2, updated_at = ?2`,
		in.Paused, now, in.PositionMS); err != nil {
		internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
