# Jukebox — Product Spec (v1)

## 1. Overview

Jukebox is a small web app for a band's weekly meetup. Each week, members pick songs from Spotify into that week's playlist. Any member can start the jukebox at any time, and it plays the latest week's picks. Members choose any song to play, and the playlist continues from there in the order songs were added.

Playback uses the admin's Spotify Premium account, which the admin authorizes once. Members never sign in to Spotify; the app plays through the admin's account on their behalf. The admin can switch the jukebox off, so nobody can play it until it is switched on again.

## 2. Goals and non-goals

**Goals (v1)**
- Members can search Spotify and add songs to the current week's playlist.
- Any member can play the jukebox at any time (while it is enabled). It plays only the latest week's picks. They choose any song; after it, the next song in the playlist plays.
- The admin starts each new week, with a title, a short description and optional small images.
- The admin can disable the jukebox, which blocks playback for all members until it is enabled again.
- Members can see what is playing and who picked it.
- Setup and running cost stay close to zero (domain only).

**Non-goals (v1)**
- Personal listening sessions, or members hearing different songs at the same time. One Spotify account can only play one stream at a time, so there is one active player at any moment.
- Members connecting their own Spotify accounts.
- Playback on mobile browsers.
- Public or commercial use.

## 3. Users and roles

| Role | Who | How they sign in |
|---|---|---|
| Host (admin) | Starts weeks, enables or disables the jukebox, manages invites. There can be several; the Spotify account belongs to the owner | Username and password. The owner adds the first host by hand; a host can promote a member |
| Member | Band members | Register once through a one-time invite link, then log in with their own username and password |

## 4. Core concepts

- **Week**: a weekly meetup period with a title, a short description and optional small images. Exactly one week is "current" (the latest) at a time. Only the admin can start a new week, which makes it current.
- **Weekly playlist**: the set of picks for one week. It lives in the app's database, not in Spotify.
- **Pick**: one song added by one member to one week's playlist.
- **Jukebox**: the shared player page. Any member can open it and press Play; the page registers as a Spotify playback device and audio plays there. The jukebox always uses the admin's Spotify account.
- **Jukebox switch**: `enabled` or `disabled`, set only by the admin. While `disabled`, no member can play.
- **Playback status**: `idle`, `playing`, `paused` or `interrupted`. A member **holds the aux** only while it is `playing` or `paused`, and only one member holds it at a time.

## 5. Functional requirements

### 5.1 Joining and login
- The host creates a **one-time invite link** from a host-only page and sets when it expires (5 minutes by default, at most 7 days).
- A person who opens the link lands on a registration page and creates their own credentials (username, password, display name). Only people with a valid link can register.
- The link is single-use: once a registration succeeds, the link is consumed and cannot be used again. Expired or used links show an error and no form.
- After registering, the member is signed in. Later visits use the login page with the same credentials.
- Passwords are stored only as hashes (argon2id or bcrypt); login attempts are rate-limited.
- **Password reset:** a host picks a member and creates a one-time link. It can reset only that member's password.
- Members cannot be removed in v1.

### 5.2 Searching songs
- A member types a query; the app shows matching tracks with cover image, title, artist(s) and album name.
- Search requests are debounced, and rate-limited per member.
- Duplicate recordings in results (same ISRC, e.g. a compilation copy) are collapsed into the most popular version.

### 5.3 Weeks and the weekly playlist
- Only the admin can start a new week. A new week has a **title**, a short **description** of its meaning, and optional **small images**. Starting it makes it the current week; the previous week becomes history.
- The admin can edit the current week's title, description and images.
- A member adds a track to the **current week's** playlist. A track can be in a week's playlist only once.
- A member can remove their own picks; the admin can remove any pick.
- The playlist is sorted by when each song was added, oldest first, and shows that date and time.
- Everyone can view the current week (title, description, images) and its playlist, including who picked each song.
- Past weeks, with their details and playlists, are kept for history.
- The admin can delete any week, with its playlist, for good. The app asks them to type `Delete` first. Deleting the current week makes the previous one current again, and later weeks are renumbered.
- Images are small (limited count and file size per week) and resized on upload.

### 5.4 Playing the jukebox
- Any logged-in member can open the jukebox page and press **Play**, at any time, while the jukebox switch is `enabled`. The page registers itself as a Spotify playback device on the admin's account.
- The jukebox only plays picks from the **latest week**, regardless of who presses Play.
- **Play from `idle` or `interrupted`:** if someone held the aux on a song from the current week, that song resumes at its last position. Otherwise the first song in the playlist plays.
- **Choosing a song:** a member can play any song in the current week's playlist. It starts from the beginning. While someone else is listening, this needs a takeover first (§5.5.1), and then the chosen song plays instead of the current one.
- **Next song:** when a song ends or is skipped, the next one in the playlist plays. After the last song it starts again from the first. Songs added meanwhile join at the end. If the current pick was removed, the first song plays next.
- When a song ends, the app starts the next song in the playlist, with a short gap. It is not queued ahead: Spotify cannot take a queued song back when the playlist changes or a member chooses another song.
- Audio plays in the browser of the member who is listening. Spotify allows one active stream per account, so only one member is the **active listener** at a time.
- Only the active listener can Pause/Stop and Skip. Anyone else must take over first. Stop makes the jukebox `idle`.
- A paused listener keeps the aux for 5 minutes. After that the jukebox becomes `idle`.
- The admin has an **Enable/Disable** button for the jukebox. On Disable, the active session stops immediately, Play is refused for every member (the backend rejects it, not only the UI), and members see "Jukebox disabled by admin". Disabling also resets playback to `idle` and forgets the current song and position. Play works again only after the admin enables it.

### 5.5 Now playing
- Members see the current song, its cover, who picked it, and progress.
- Members' screens get this from the app, never from Spotify directly.
- Every page shows who is the active listener, e.g. "🎧 Linh has the aux", with the current song. When nobody is listening it shows "Nobody's on the aux. Hit play and it's yours." While the status is `interrupted`, every member is also told that someone else took over the Spotify account.

### 5.5.1 Taking over the stream
- If nobody is listening, Play just starts. No prompt.
- If another member is listening, pressing Play shows a prompt: "Linh is vibing to the jukebox right now. Steal the aux?" with the buttons **Steal it 😈** and **Nah, let them vibe**.
- On confirm, the app transfers playback to the new member's browser. The **current song continues at its current position**; it is not restarted or replaced by another song.
- The previous listener cannot refuse. Their page shows "Minh stole the aux. Your music has left the building." with a **Steal it back** button, which uses the same prompt flow.
- The backend enforces this: a Play request while another member is listening is rejected unless it explicitly confirms a takeover. The prompt is not the only guard.
- A listener with no heartbeat for about 30 seconds (tab closed, laptop asleep) is treated as idle, so nobody is asked to confirm against a dead session.
- A second tab of the same member counts as a takeover from the first tab, with the same prompt.
- If two members confirm at the same time, the last request wins and the other gets the "stole the aux" notice.
- The admin's Disable switch stops the active listener and blocks Play and takeover for everyone.

### 5.6 Recovering playback
The jukebox account is the admin's Spotify account used by the app. While a member holds the aux, the backend asks Spotify for the player state every few seconds and compares it with what it recorded:

| Spotify reports | Meaning | Behavior |
|---|---|---|
| The recorded song, on the listener's device | Nobody else is using the account | Save the position |
| The queued song, on the listener's device | Normal song change | It becomes the current song |
| The recorded song, paused, on the listener's device | The listener paused | `paused`; the 5-minute limit starts |
| Nothing playing, or the listener's page disconnected | Page closed or reloaded | Wait; when the page reconnects, resume the recorded song. If the listener never returns, the jukebox becomes `idle` after the heartbeat timeout (§5.5.1) |
| A different song or device, after a member takeover the app started (§5.5.1) | Member takeover | Normal: the new listener becomes active, and the old page shows the "stole the aux" notice |
| A different song or device, with no takeover from the app | Someone outside the app is using the account | `interrupted` |

**After an outside takeover** (`interrupted`)
- Nobody holds the aux. Every member sees that the jukebox was interrupted.
- Any member can press Play, with no takeover prompt. The same rules as from `idle` apply (§5.4).
- The app does not fight back or resume by itself.

While nobody holds the aux or the jukebox is `disabled`, the app does not check or touch playback, so the admin can use their Spotify normally. The next Play takes over the account without a prompt.

## 6. Spotify integration

### 6.1 What Spotify does vs. what the app does

| Responsibility | Owner |
|---|---|
| Song catalog search | Spotify |
| Audio streaming to the jukebox page | Spotify (Web Playback SDK) |
| Weeks, picks, members, playlist order | App |
| Deciding what plays next | App |

### 6.2 Authorization
- The app uses **one token type**: the host's user token, obtained through the Authorization Code flow. It is used for search, playback control, reading player state, and the jukebox page's player.
- The host connects once from a host-only page. The backend stores the **refresh token**, encrypted, and refreshes the 1-hour access token automatically.
- The client secret and refresh token never leave the backend. The jukebox page receives only short-lived access tokens, from an endpoint open to logged-in members and refused while the jukebox is `disabled`.
- Because members' browsers receive the admin's access token (needed by the Web Playback SDK), that token carries the playback scopes below. Members are invited and trusted; the token lives for at most 1 hour and is never stored on the client.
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
| Play, pause and skip on the jukebox (only while enabled) | ✓ | ✓ |
| Remove any pick | | ✓ |
| Start a new week; edit week title, description and images | | ✓ |
| Delete a week | | ✓ |
| Enable or disable the jukebox | | ✓ |
| Connect Spotify | | ✓ |
| Create invite links | | ✓ |
| Create password reset links; promote a member to host | | ✓ |
| Register (valid invite link only), log in | ✓ | ✓ |

- Sessions use JWTs: a short-lived access token and a longer-lived refresh token, with no server-side revocation.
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

### 8.1 Data model

| Table | Key fields |
|---|---|
| `members` | id, username (unique), password_hash, display_name, role, created_at |
| `invites` | id, token_hash, created_by, created_at, expires_at, used_at, used_by, revoked_at |
| `weeks` | id, title, description, started_at, started_by (the current week is the one with the latest `started_at`) |
| `week_images` | id, week_id, image_url, caption, position |
| `picks` | id, week_id, member_id, track_uri, isrc, title, artists, album, image_url, duration_ms, added_at, played_at (unused since random play was dropped) |
| `password_resets` | id, member_id, token_hash, created_by, created_at, expires_at, used_at, revoked_at |
| `spotify_connection` | id (always 1), refresh_token_encrypted, authorized_at, expires_at |
| `jukebox_state` | id (always 1), enabled (admin switch), playback_status (idle/playing/paused/interrupted), active_member_id, device_id, current_track_uri, last_position_ms, next_track_uri, paused_at, last_heartbeat_at, updated_at |

## 9. Deployment

### 9.1 Frontend
- GitHub Actions workflow, triggered manually:
  1. Build the React app.
  2. Deploy to Cloudflare Pages as a **preview**; the run shows the preview URL.
  3. Check that the preview serves the new build, then wait for the host's approval (GitHub Environment `prod` with a required reviewer). The preview itself needs no approval.
  4. Deploy the **same build** to production.
- Cloudflare Pages project `jukebox` uses Direct Upload, with production branch `main`.
- The Cloudflare API token has only **Cloudflare Pages: Edit**; it is stored with the account ID as a secret of the GitHub Environments `staging` and `prod`.
- Real Spotify playback is never tested in CI.

### 9.2 Backend and domain
- One custom domain on Cloudflare Registrar, e.g. `jukebox.<domain>` for the frontend and `api.<domain>` for the backend.
- HTTPS everywhere. Spotify redirect URIs are registered for `http://127.0.0.1:8080/callback` (local) and the production callback.
- The backend allows CORS from the production frontend and from preview URLs.

## 10. Open questions

1. ~~Week boundary~~ Decided: the admin starts each new week manually.
1a. **Week images**: the table stores an `image_url`. Still open: where the files are stored (e.g. Cloudflare R2 free tier), and the limits (count, size).
1b. ~~Takeover between members~~ Decided: the new member confirms a prompt, and the old listener cannot refuse (§5.5.1).
1c. ~~Where audio plays~~ Decided: in the active listener's browser (§5.4).
1d. **Heartbeat timeout**: is about 30 seconds the right time before an unresponsive listener is treated as idle?
2. ~~Random strategy~~ Decided: no random play. Members choose any song, then the playlist continues in the order songs were added (§5.4).
3. ~~End of playlist~~ Decided: start again from the first song (§5.4).
4. **Pick limits**: maximum picks per member per week? (Decided: a song can be added only once per week.)
5. ~~Takeover behavior~~ Decided: an outside takeover sets `interrupted` (§5.6).
6. ~~Backend hosting and database~~ Decided: a DigitalOcean Droplet with SQLite.
7. **Link expiry**: invite links are decided: the host sets the expiry per link (§5.1). Still open: how long a password reset link is valid.
8. ~~Password reset~~ Decided: a host creates a one-time link for one member (§5.1).
9. ~~Host account~~ Decided: a member row with `role=host`; several are allowed, and the owner adds the first by hand (§3).
10. ~~Member removal~~ Decided: none in v1 (§5.1).

## 11. Future ideas

- Personal listening sessions, using each member's own Spotify login (e.g. Spotify's embedded player).
- Saving each week's playlist into the host's Spotify account.
- Voting or "play next" requests during the meetup. Members would vote on which pick plays next, giving them a bit of control over the shared stream. The app already decides the next song, so votes would only change how it is chosen. Votes must close before the lookahead queue point, so the app should queue only one song ahead.
- An app-only token for search as a fallback when the host connection is down.