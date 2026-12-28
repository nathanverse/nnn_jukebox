# App state

As of 2026-12-28. This is a snapshot; the code and `docs/spec-v1.md` win if they disagree with it.

## Summary

Members can register, log in, search Spotify and add songs to the current week on the live site. Playback is not built.

## Live

| Part | Version | Where |
|---|---|---|
| Web | `v0.1.5` | https://nhomnhacnheo.fans (Cloudflare Pages) |
| Backend | `api-v0.1.6` | https://api.nhomnhacnheo.fans (DigitalOcean Droplet, Go behind Caddy) |
| Database | migration 3 | SQLite, `/var/lib/jukebox/jukebox.db` |

## Implemented

- Login and logout. Sessions use JWTs: access token 15 minutes, refresh token 30 days.
- Host-only invite links, single use (5 minutes by default, up to 7 days), and registration through them. The first host was added by hand.
- Spotify connection (host only, lasts 6 months) and song search. The owner confirmed search works on the live site.
- The owner confirmed weeks and adding songs work on the live site.
- Weeks: the host starts and edits them; past weeks are read-only.
- Deleting a week: a host deletes any week and its songs for good after typing `Delete`. Deleting the current week makes the previous one current again, and later weeks are renumbered.
- Picks: members add songs from search and remove their own; a host removes any. A song appears once per week.
- Web pages: `/` (jukebox layout: week, songs, history; the player is a placeholder), `/host` (week, Spotify, invites), `/register#<token>`, `/spotify/callback`, `/releases` (public feature list in Vietnamese). The design mock-up is at `/prototype.html`.

## API

| Route | Who |
|---|---|
| `GET /healthz`, `GET /version` | anyone |
| `POST /auth/login`, `POST /auth/refresh` | anyone |
| `POST /invites/check`, `POST /auth/register` | holder of an invite link |
| `GET /auth/me`, `GET /search`, `GET /weeks`, `GET /weeks/{id}`, `POST /picks`, `POST /picks/{id}/remove` | signed in |
| `POST /invites`, `POST /weeks`, `POST /weeks/current`, `POST /weeks/{id}/delete`, `GET /spotify`, `POST /spotify/connect`, `POST /spotify/callback` | host |

## Next

1. Playback: play any song of the current week, then the next in the order added, with Play, Pause and Skip (spec 5.4). Tasks `docs/tasks/13_backend_playback.md`, then `docs/tasks/14_frontend_playback.md`.
2. One active listener: takeover, now playing on every member's screen, outside takeover (spec 5.5 and 5.6).
3. The host's enable/disable switch.

Later: week images (storage and limits undecided, open question 1a), password reset, promoting a member to host.

Still to decide: heartbeat timeout (1d), picks per member (4), reset link expiry (7).

## Delivery

GitHub Actions, described in `.claude/skills/deploy/`.

| Target | How it ships | Approval |
|---|---|---|
| Web | `deploy-web.yml` (staging), then `promote-web.yml` | owner, in chat and in the GitHub `prod` environment |
| Backend | `deploy-backend.yml` | owner, GitHub `prod` environment |
| Database | `migrate-db.yml`, backs the database up first | owner, GitHub `prod` environment |

`notify-owner.yml` tells the owner when something is waiting for them. CI runs on pull requests (`ci-backend.yml`, `ci-web.yml`). Frontend work follows `.claude/skills/frontend-dev/`: the owner reviews screenshots first.

Secrets are sops-encrypted in `backend/env/secrets/` (`JWT_SECRET`, `SPOTIFY_CLIENT_SECRET`). Other settings are in `backend/env/production.env`.

## Known gaps

- The app's fonts have no Vietnamese letters, so names and week titles in Vietnamese fall back to another typeface. Only `/releases` uses a font that has them.
- `/releases` is written by hand (`web/src/Releases.tsx`); update it when a feature ships. It still promises random order; task 14 corrects it.
- Login cannot be tried on the staging preview: the backend accepts only `https://nhomnhacnheo.fans`. Spec 9.2 says preview URLs are allowed too.
- Signed-in sessions cannot be revoked. This was accepted for now.
- Database backups are taken only before a migration, as far as this repository shows.
- `npm audit` reports high-severity issues in `ws`, pulled in by `wrangler` (the deploy tool).
- Checkboxes in the task files are mostly unticked although the work has shipped.
- The `CLAUDE.md` command for writing a sops secret needs `--filename-override`.
