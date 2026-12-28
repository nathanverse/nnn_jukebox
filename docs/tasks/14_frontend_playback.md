# Task 14 — Frontend: Playback

## Overview
Context: the API is task 13. The left side of the jukebox page is a placeholder that says playback is still to be built. Layout from `web/public/prototype.html` and `docs/design/DESIGN.md`. The owner approves screenshots first (`.claude/skills/frontend-dev/`).

Description: play songs in the member's browser, from the song they choose, and show when each song was added.

## What to do
- [ ] **Mock and approval:** song list with the added column and play buttons, and the player when idle, playing, paused, in use by someone else, and in error
- [ ] **Added column:** the date and time each song was added, in the member's local time, oldest first
- [ ] **Play a song:** a play control on every song of the current week; past weeks have none. The playing song is marked in the list
- [ ] **Player:** Spotify Web Playback SDK in the page. Cover, title, artists, who picked it, progress, and Play, Pause and Skip
- [ ] **Play with no song chosen:** resumes the last song, or starts from the first
- [ ] **Heartbeat:** report to the backend while the page is the listener
- [ ] **Messages:** no songs yet, someone else is listening, Spotify not connected, browser not supported
- [ ] **Spotify attribution** next to the player (spec 6.4)
- [ ] **Release page:** move playback to what works, and drop "ngẫu nhiên" (random order)

Out of scope: takeover prompt, live now playing on other members' screens, the host's enable/disable switch, sorting by other columns.

## Outcomes
- A member clicks any song in the current week and hears it; the next song in the list follows on its own
- Every song shows when it was added, and the list order matches
- Pause and Skip work, and the playing song is clear in the list
- The owner confirms real playback on the live site; it cannot be tested in CI or on the staging preview
