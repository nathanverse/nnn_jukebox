# Task 09 — Frontend: Spotify connection and song search

## Overview
Context: the API is task 08. The full jukebox page (task 01) comes later; this adds to the signed-in home page. Follow `docs/design/DESIGN.md`.

Description: a host control that connects Spotify, the callback page, and a song search box.

## What to do
- [ ] **Connection (hosts only):** show not connected, expired, or connected until a date; a button to connect or reconnect
- [ ] **Callback page** `/spotify/callback`: finish the connection, then return home; show the error if it fails
- [ ] **Search:** debounced, from 2 characters, showing cover, title, artists and album, with a link to each track on Spotify (attribution)

Out of scope: adding a song to a week, the jukebox layout.

## Outcomes
- A host connects and reconnects from the home page; members see no connection control
- Typing a song name lists matching tracks; errors are shown in plain words
