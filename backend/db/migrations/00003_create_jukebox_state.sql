-- +goose Up
-- What the jukebox is doing now (spec 5.4 to 5.6). Exactly one row, inserted
-- below. The 30 second heartbeat and 5 minute pause limits live in app code.
--
-- A member holds the aux only while 'playing' or 'paused'. 'interrupted' means
-- someone outside the app took over the Spotify account, and nobody holds it.

CREATE TABLE jukebox_state (
    id                INTEGER PRIMARY KEY CHECK (id = 1),
    enabled           INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
    playback_status   TEXT NOT NULL DEFAULT 'idle'
        CHECK (playback_status IN ('idle', 'playing', 'paused', 'interrupted')),
    active_member_id  INTEGER REFERENCES members (id),
    device_id         TEXT,
    -- Kept when the status goes idle, so the next Play can resume the song.
    current_track_uri TEXT CHECK (current_track_uri GLOB 'spotify:track:?*'),
    last_position_ms  INTEGER CHECK (last_position_ms >= 0),
    next_track_uri    TEXT CHECK (next_track_uri GLOB 'spotify:track:?*'),
    paused_at         TEXT
        CHECK (paused_at IS strftime('%Y-%m-%dT%H:%M:%fZ', paused_at)),
    last_heartbeat_at TEXT
        CHECK (last_heartbeat_at IS strftime('%Y-%m-%dT%H:%M:%fZ', last_heartbeat_at)),
    updated_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (updated_at IS strftime('%Y-%m-%dT%H:%M:%fZ', updated_at)),
    CHECK ((active_member_id IS NOT NULL) = (playback_status IN ('playing', 'paused'))),
    CHECK ((paused_at IS NOT NULL) = (playback_status = 'paused')),
    CHECK (enabled = 1 OR playback_status = 'idle')
) STRICT;

INSERT INTO jukebox_state (id) VALUES (1);
