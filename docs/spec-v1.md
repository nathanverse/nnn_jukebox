# Jukebox — Product Spec (v1)

## 1. Overview

Jukebox is a small web app for a band's weekly meetup. Each week, members pick songs from Spotify into that week's playlist. At the meetup, a shared jukebox page plays the current week's picks in random order through one speaker.

Playback uses the host's Spotify Premium account. Members never sign in to Spotify.

## 2. Goals and non-goals

**Goals (v1)**
- Members can search Spotify and add songs to the current week's playlist.
- One central jukebox plays the latest week's picks in random order for everyone in the room.
- Members can see what is playing and who picked it.
- Setup and running cost stay close to zero (domain only).

**Non-goals (v1)**
- Personal listening sessions, or members hearing different songs at the same time. One Spotify account can only play one stream at a time.
- Members connecting their own Spotify accounts.
- Playback on mobile browsers.
- Public or commercial use.

## 3. Users and roles

| Role | Who | How they sign in |
|---|---|---|
| Host | The owner of the Spotify Premium account; runs the jukebox at meetups | Admin password, then a one-time Spotify connection |
| Member | Band members | Join link or room code, plus a display name |

## 4. Core concepts

- **Week**: a weekly meetup period. Exactly one week is "current" at a time.
- **Weekly playlist**: the set of picks for one week. It lives in the app's database, not in Spotify.
- **Pick**: one song added by one member to one week's playlist.
- **Jukebox**: the shared player page, open on the meetup laptop connected to the speaker. It is the only place audio plays.
- **Jukebox state**: `running` or `stopped`, set by the host.

## 5. Functional requirements

### 5.1 Joining
- A member opens the join link (or enters the room code) and a display name, and gets a member session.
- The host can rotate the room code if it leaks.

### 5.2 Searching songs
- A member types a query; the app shows matching tracks with cover image, title, artist(s) and album name.
- Search requests are debounced, and rate-limited per member.
- Duplicate recordings in results (same ISRC, e.g. a compilation copy) are collapsed into the most popular version.

### 5.3 Managing the weekly playlist
- A member adds a track to the **current week's** playlist.
- A member can remove their own picks; the host can remove any pick.
- Everyone can view the current week's playlist, including who picked each song.
- Past weeks' playlists are kept for history.

### 5.4 Playing the jukebox
- The host opens the jukebox page on the meetup laptop and presses **Start**. The page registers itself as a Spotify playback device.
- The jukebox only plays picks from the **latest week**.
- The app picks a random, not-yet-played song, starts it, and marks it played.
- Shortly before a song ends, the app picks the next song and queues it, so playback continues without gaps.
- Host controls: Start, Stop, Skip.

### 5.5 Now playing
- Members see the current song, its cover, who picked it, and progress.
- Members' screens get this from the app, never from Spotify directly.

### 5.6 Recovering playback
While the jukebox is `running`, the app compares what Spotify reports with the song it last started:

| Spotify reports | Meaning | Behavior |
|---|---|---|
| The song the jukebox started | Normal | Continue |
| Nothing playing, or jukebox page disconnected | Page closed or reloaded | Wait; when the page reconnects, play a song from the current week |
| A different song or device | Host's account used elsewhere | Pause the jukebox and show "Playback taken over" on the jukebox page |

While the jukebox is `stopped`, the app never touches playback, so the host can use their Spotify normally.

## 6. Spotify integration

### 6.1 What Spotify does vs. what the app does

| Responsibility | Owner |
|---|---|
| Song catalog search | Spotify |
| Audio streaming to the jukebox page | Spotify (Web Playback SDK) |
| Weeks, picks, members, randomness, played tracking | App |
| Deciding what plays next | App |

### 6.2 Authorization
- The app uses **one token type**: the host's user token, obtained through the Authorization Code flow. It is used for search, playback control, reading player state, and the jukebox page's player.
- The host connects once from a host-only page. The backend stores the **refresh token**, encrypted, and refreshes the 1-hour access token automatically.
- The client secret and refresh token never leave the backend. The jukebox page receives only short-lived access tokens, from a host-only endpoint.
- Scopes: `user-read-playback-state`, `user-modify-playback-state`, `streaming`, `user-read-email`, `user-read-private`.
- The OAuth `state` parameter is generated and checked at the callback.

### 6.3 Token lifetime
- Access token: 1 hour; refreshed automatically.
- Refresh token: expires **6 months** after the host's approval. If a refresh returns a new refresh token, the stored one is replaced.
- When a refresh fails with `invalid_grant`, the app marks Spotify as disconnected and asks the host to reconnect. It does not retry.
- The host admin page shows when the connection will expire.

### 6.4 Platform constraints
- Requires the host's Spotify Premium account.
- Development Mode: at most 5 Spotify accounts may authorize the app (only the host does). API quota is shared per developer account.
- Search returns about 10 results per request in Development Mode.
- Search requests use `market=VN` to get playability for Vietnam and smaller responses.
- Spotify attribution (logo or link) is shown next to Spotify content.
- Personal, non-commercial use only. Playback is for private meetups, not public venues.
- The jukebox page needs a desktop browser (Chrome, Firefox or Edge) and a user click before audio can start.

## 7. App authentication and authorization

| Action | Member | Host |
|---|---|---|
| Search, add a pick, view playlist and now playing | ✓ | ✓ |
| Remove own pick | ✓ | ✓ |
| Remove any pick; Start, Stop, Skip | | ✓ |
| Connect Spotify, open the jukebox player, rotate the room code | | ✓ |

- Sessions use signed cookies with the member's ID and role.
- Role checks are enforced on the backend for every request.

## 8. Architecture

```
Member phones ──▶ Go backend ──▶ Spotify Web API ──▶ Spotify streaming
                    ▲                                        │
Jukebox page ───────┘ (device id, token)                     ▼
(host browser, Web Playback SDK) ◀──────────── audio ────────┘
```

- **Frontend**: React + Vite (TypeScript), static build hosted on Cloudflare Pages.
- **Backend**: Go. Owns sessions, picks, weeks, the playback loop, and all Spotify calls.
- **Database**: stores members, weeks, picks, the Spotify connection and jukebox state.

### 8.1 Data model (draft)

| Table | Key fields |
|---|---|
| `members` | id, display_name, role, created_at |
| `weeks` | id, starts_on, ends_on |
| `picks` | id, week_id, member_id, track_uri, isrc, title, artists, album, image_url, duration_ms, added_at, played_at |
| `spotify_connection` | refresh_token (encrypted), authorized_at, expires_at |
| `jukebox_state` | status (running/stopped), current_track_uri, device_id, updated_at |

## 9. Deployment

### 9.1 Frontend
- GitHub Actions workflow, triggered manually:
  1. Build the React app.
  2. Deploy to Cloudflare Pages as a **preview**; the run shows the preview URL.
  3. Wait for the host's approval (GitHub Environment `production` with a required reviewer).
  4. Deploy the **same build** to production.
- Cloudflare Pages project `jukebox` uses Direct Upload, with production branch `main`.
- The Cloudflare API token has only **Cloudflare Pages: Edit**; it is stored as a GitHub secret with the account ID.
- Previews are checked by hand; real Spotify playback is never tested in CI.

### 9.2 Backend and domain
- One custom domain on Cloudflare Registrar, e.g. `jukebox.<domain>` for the frontend and `api.<domain>` for the backend.
- HTTPS everywhere. Spotify redirect URIs are registered for `http://127.0.0.1:8080/callback` (local) and the production callback.
- The backend allows CORS from the production frontend and from preview URLs. If previews need sessions, cookies use `SameSite=None; Secure`.

## 10. Open questions

1. **Week boundary**: when does a new week start? For example, the day after each meetup, or a fixed weekday.
2. **Random strategy**: uniform over all picks, or pick a random member first so each member gets a fair share?
3. **End of playlist**: when every pick has played, stop, or reshuffle and replay?
4. **Pick limits**: maximum picks per member per week? Can the same song be added twice in a week?
5. **Takeover behavior**: always pause, or let the host choose to take control back?
6. **Backend hosting and database**: where the Go backend runs, and which database to use.

## 11. Future ideas

- Personal listening sessions, using each member's own Spotify login (e.g. Spotify's embedded player).
- Saving each week's playlist into the host's Spotify account.
- Voting or "play next" requests during the meetup.
- An app-only token for search as a fallback when the host connection is down.