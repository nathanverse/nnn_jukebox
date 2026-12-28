# Task 13 — Backend: Playback

## Overview
Context: members can add songs but nothing plays (`docs/spec-v1.md` 5.4, 6.2). The host's Spotify connection already has the playback scopes (task 08), and the `jukebox_state` table exists (migration 00003), so no migration is expected. The player page is task 14.

Description: let one member at a time play the current week's songs. They start from any song, and the playlist continues in the order songs were added.

## What to do
- [x] **Added time:** `GET /weeks/{id}` returns `addedAt` for each pick. The order stays `added_at`, then `id`, oldest first
- [x] **Player token (signed in):** an endpoint that gives the page a short-lived Spotify access token for the Web Playback SDK. Never the refresh token; refused when Spotify is not connected
- [x] **Play:** takes the page's device ID and, optionally, a pick. With a pick, that song starts from the beginning; it must be in the current week. Without one, resume the last song at its position, or play the first song if there is none
- [x] **Pause and Skip:** the active listener only. The page pauses its own player and reports it. Skip plays the next song
- [x] **Next song:** the next in the playlist; after the last, the first again. Start it when the current song ends (not queued ahead: Spotify cannot take a queued song back), so newly added songs count. If the current pick was removed, the first song is next
- [x] **One listener:** while another member is listening, refuse Play with a clear error. Takeover comes later
- [x] **Heartbeat:** the page reports that it is open, with song and position. No report for 30 seconds, or paused for 5 minutes, makes the jukebox `idle`, so a closed tab never blocks others
- [x] **Deleted week:** if the current week is deleted or a new one starts, the next song comes from the week that is now current
- [x] **Errors:** codes for no songs, no Spotify connection, no Premium, and device not found
- [x] **Tests** against a fake Spotify: choosing a song, order, wrap-around, songs added or removed while playing, refusal for a second member, timeouts

Out of scope: takeover, outside takeover (`interrupted`), the host's enable/disable switch, random order. `picks.played_at` stays unused.

## Outcomes
- A member plays any song of the current week; when it ends, the next one by added time plays, and after the last the first
- A second member cannot start, pause or skip while someone is listening, and can start 30 seconds after the listener's tab closes
- A song from a past week cannot be played
- No refresh token or client secret reaches the browser or the logs
