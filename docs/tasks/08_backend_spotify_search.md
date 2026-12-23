# Task 08 — Backend: Spotify connection and song search

## Overview
Context: picks and playback both need Spotify (`docs/spec-v1.md` 5.2 and 6). The `spotify_connection` table exists (migration 00002), so no migration is expected. The web pages are task 09.

Description: let a host connect the Spotify account once, keep it connected, and let members search tracks through the backend.

## What to do
- [ ] **Connect (host only):** `POST /spotify/connect` returns the Spotify consent URL (scopes from spec 6.2) with a single-use `state` that lasts 10 minutes. Spotify redirects to the web app, which sends `code` and `state` to `POST /spotify/callback`; only the host who started may finish
- [ ] **Store:** the refresh token, encrypted with a key derived from `JWT_SECRET`; `expires_at` is 6 months after consent. Changing `JWT_SECRET` means connecting again
- [ ] **Tokens:** cache the access token in memory, refresh it when needed, store a rotated refresh token. On `invalid_grant`, mark the connection expired and do not retry
- [ ] **Status (host only):** `GET /spotify` says whether it is configured and connected, and when it expires
- [ ] **Search (signed in):** `GET /search?q=` asks for 10 tracks with `market=VN`, drops unplayable ones, keeps one result per ISRC, and is rate-limited per member
- [ ] **Config:** `SPOTIFY_CLIENT_ID` and `SPOTIFY_REDIRECT_URI` in `production.env`, `SPOTIFY_CLIENT_SECRET` as a sops secret from the owner; every name in `backend/.env.example`. Without them the server runs and Spotify is off
- [ ] **Tests** against a fake Spotify

Out of scope: adding picks, weeks, playback, sending access tokens to the browser.

## Owner setup
1. Create an app at https://developer.spotify.com/dashboard (needs Spotify Premium; Web API and Web Playback SDK).
2. Add the redirect URI `https://nhomnhacnheo.fans/spotify/callback`.
3. Put the client ID in `backend/env/production.env`.
4. Encrypt the client secret into `backend/env/secrets/SPOTIFY_CLIENT_SECRET.enc`. The backend deploy refuses a release until this file exists.

## Outcomes
- A host connects Spotify on the live site and sees when the connection expires
- A member searches and gets tracks with cover, title, artists and album
- No Spotify token or client secret reaches the browser, the logs or the database in plain text
- A member cannot connect Spotify or read its status
