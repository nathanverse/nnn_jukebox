-- +goose Up
-- Core tables (spec 8.1). jukebox_state follows in a later migration.
--
-- Timestamps are UTC text, "2026-12-22T09:30:00.000Z", which sorts in time
-- order. Each CHECK "x IS strftime(..., x)" rejects any other form.
--
-- Uniqueness is in separate indexes so a later migration can drop one. A
-- UNIQUE inside CREATE TABLE cannot be dropped without rebuilding the table.

CREATE TABLE members (
    id            INTEGER PRIMARY KEY,
    username      TEXT NOT NULL CHECK (length(username) > 0),
    -- argon2id or bcrypt, never a plain password.
    password_hash TEXT NOT NULL
        CHECK (password_hash GLOB '$argon2id$*' OR password_hash GLOB '$2[aby]$*'),
    display_name  TEXT NOT NULL CHECK (length(display_name) > 0),
    role          TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('host', 'member')),
    created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (created_at IS strftime('%Y-%m-%dT%H:%M:%fZ', created_at))
) STRICT;

-- Look usernames up with "username = ? COLLATE NOCASE" to use this index.
CREATE UNIQUE INDEX members_username ON members (username COLLATE NOCASE);

CREATE TABLE invites (
    id         INTEGER PRIMARY KEY,
    -- SHA-256 of the token, lowercase hex. The token itself is never stored.
    token_hash TEXT NOT NULL
        CHECK (length(token_hash) = 64 AND token_hash NOT GLOB '*[^0-9a-f]*'),
    created_by INTEGER NOT NULL REFERENCES members (id),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (created_at IS strftime('%Y-%m-%dT%H:%M:%fZ', created_at)),
    expires_at TEXT NOT NULL
        CHECK (expires_at IS strftime('%Y-%m-%dT%H:%M:%fZ', expires_at)),
    used_at    TEXT CHECK (used_at IS strftime('%Y-%m-%dT%H:%M:%fZ', used_at)),
    used_by    INTEGER REFERENCES members (id),
    revoked_at TEXT CHECK (revoked_at IS strftime('%Y-%m-%dT%H:%M:%fZ', revoked_at)),
    CHECK (expires_at > created_at),
    CHECK ((used_at IS NULL) = (used_by IS NULL)),
    CHECK (used_at IS NULL OR revoked_at IS NULL)
) STRICT;

CREATE UNIQUE INDEX invites_token_hash ON invites (token_hash);
-- A member registers through one invite only.
CREATE UNIQUE INDEX invites_used_by ON invites (used_by);

-- A one-time link, made by a host, that resets one member's password.
CREATE TABLE password_resets (
    id         INTEGER PRIMARY KEY,
    member_id  INTEGER NOT NULL REFERENCES members (id),
    token_hash TEXT NOT NULL
        CHECK (length(token_hash) = 64 AND token_hash NOT GLOB '*[^0-9a-f]*'),
    created_by INTEGER NOT NULL REFERENCES members (id),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (created_at IS strftime('%Y-%m-%dT%H:%M:%fZ', created_at)),
    expires_at TEXT NOT NULL
        CHECK (expires_at IS strftime('%Y-%m-%dT%H:%M:%fZ', expires_at)),
    used_at    TEXT CHECK (used_at IS strftime('%Y-%m-%dT%H:%M:%fZ', used_at)),
    revoked_at TEXT CHECK (revoked_at IS strftime('%Y-%m-%dT%H:%M:%fZ', revoked_at)),
    CHECK (expires_at > created_at),
    CHECK (used_at IS NULL OR revoked_at IS NULL)
) STRICT;

CREATE UNIQUE INDEX password_resets_token_hash ON password_resets (token_hash);

CREATE TABLE weeks (
    id          INTEGER PRIMARY KEY,
    title       TEXT NOT NULL CHECK (length(title) > 0),
    description TEXT NOT NULL DEFAULT '',
    started_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (started_at IS strftime('%Y-%m-%dT%H:%M:%fZ', started_at)),
    started_by  INTEGER NOT NULL REFERENCES members (id)
) STRICT;

-- The current week is the latest one; unique so there is never a tie.
CREATE UNIQUE INDEX weeks_started_at ON weeks (started_at);

CREATE TABLE week_images (
    id        INTEGER PRIMARY KEY,
    week_id   INTEGER NOT NULL REFERENCES weeks (id),
    image_url TEXT NOT NULL CHECK (length(image_url) > 0),
    caption   TEXT,
    position  INTEGER NOT NULL CHECK (position >= 0)
) STRICT;

-- Not unique: SQLite checks each row, so swapping two positions would fail.
CREATE INDEX week_images_week ON week_images (week_id, position);

CREATE TABLE picks (
    id          INTEGER PRIMARY KEY,
    week_id     INTEGER NOT NULL REFERENCES weeks (id),
    member_id   INTEGER NOT NULL REFERENCES members (id),
    track_uri   TEXT NOT NULL CHECK (track_uri GLOB 'spotify:track:?*'),
    isrc        TEXT, -- not every Spotify track has one
    title       TEXT NOT NULL,
    artists     TEXT NOT NULL,
    album       TEXT NOT NULL,
    image_url   TEXT,
    duration_ms INTEGER NOT NULL CHECK (duration_ms > 0),
    added_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
        CHECK (added_at IS strftime('%Y-%m-%dT%H:%M:%fZ', added_at)),
    -- NULL until played; cleared when the week's list starts over.
    played_at   TEXT CHECK (played_at IS strftime('%Y-%m-%dT%H:%M:%fZ', played_at))
) STRICT;

-- A song appears once per week. Also serves "all picks of a week".
CREATE UNIQUE INDEX picks_week_track ON picks (week_id, track_uri);

-- At most one row: the only allowed id is 1.
CREATE TABLE spotify_connection (
    id                      INTEGER PRIMARY KEY CHECK (id = 1),
    -- BLOB, so a plain token string is rejected.
    refresh_token_encrypted BLOB NOT NULL CHECK (length(refresh_token_encrypted) > 0),
    authorized_at           TEXT NOT NULL
        CHECK (authorized_at IS strftime('%Y-%m-%dT%H:%M:%fZ', authorized_at)),
    expires_at              TEXT NOT NULL
        CHECK (expires_at IS strftime('%Y-%m-%dT%H:%M:%fZ', expires_at)),
    CHECK (expires_at > authorized_at)
) STRICT;
