# Task 09 — Frontend: Spotify connection and song search

## Overview
Context: the API is task 08. This starts the jukebox page from task 01: search sits on its right side, and host controls move to `/host`. Follow `docs/design/DESIGN.md`.

Description: the jukebox page layout with song search, a host settings page that connects Spotify, and the callback page.

## What to do
- [ ] **Jukebox page** `/`: player on the left (placeholder until playback exists), search on the right
- [ ] **Host settings** `/host`: invite control and Spotify connection
- [ ] **Connection (hosts only):** show not connected, expired, or connected until a date; a button to connect or reconnect
- [ ] **Callback page** `/spotify/callback`: finish the connection, then return to host settings; show the error if it fails
- [ ] **Search:** debounced, from 2 characters, showing cover, title, artists and album, with a link to each track on Spotify (attribution)

Out of scope: adding a song to a week, weeks and history, playback.

## Outcomes
- A host connects and reconnects from host settings; members see no connection control
- Typing a song name lists matching tracks; errors are shown in plain words
