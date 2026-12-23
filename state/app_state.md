# App state

As of 2026-12-23. This is a snapshot; the code and `docs/spec-v1.md` win if they disagree with it.

## Summary

Members can be invited, register, and log in on the live site. The jukebox itself (songs, weeks, Spotify playback) is not built.

## Live

| Part | Version | Where |
|---|---|---|
| Web | `v0.1.1` | https://nhomnhacnheo.fans (Cloudflare Pages) |
| Backend | `api-v0.1.3` | https://api.nhomnhacnheo.fans (DigitalOcean Droplet, Go behind Caddy) |
| Database | migration 3 | SQLite, `/var/lib/jukebox/jukebox.db` |

## What works

The owner confirmed on the live site that host login and invites work.

- Login and logout. Sessions use JWTs: access token 15 minutes, refresh token 30 days.
- Host-only invite links, single use, expiring after 5 minutes by default (1 minute to 7 days).
- Registration through an invite link.
- The first host was added to the database by hand. The server creates none.

The jukebox design mock-up that used to be the front page is at `/prototype.html`.

## API

| Route | Who |
|---|---|
| `GET /healthz`, `GET /version` | anyone |
| `POST /auth/login`, `POST /auth/refresh` | anyone |
| `GET /auth/me` | signed in |
| `POST /invites` | host |
| `POST /invites/check`, `POST /auth/register` | holder of an invite link |

Login, register and invite check share a limit of 30 requests per minute per client.

## Web pages

`/` (login, or home when signed in; hosts get the invite control) and `/register#<token>`.

## Database

The tables for weeks, picks, password resets, the Spotify connection and jukebox state exist. No feature uses them yet, apart from the health check, which reads `jukebox_state`.

## Not built

- Spotify connection and song search
- Weeks and the weekly playlist
- Jukebox playback, takeover, now playing and the on/off switch
- Password reset, promoting a member to host
- Removing members and revoking or listing invites (not planned for v1)

## Delivery

GitHub Actions, described in `.claude/skills/deploy/`.

| Target | How it ships | Approval |
|---|---|---|
| Web | `deploy-web.yml` (staging), then `promote-web.yml` | owner, in chat |
| Backend | `deploy-backend.yml` | owner, GitHub `prod` environment |
| Database | `migrate-db.yml`, backs the database up first | owner, GitHub `prod` environment |

`notify-owner.yml` tells the owner when something is waiting for them. CI runs on pull requests (`ci-backend.yml`, `ci-web.yml`).

Secrets are sops-encrypted in `backend/env/secrets/` (today only `JWT_SECRET`). Other settings are in `backend/env/production.env`.

## Known gaps

- Login cannot be tried on the staging preview: the backend accepts only `https://nhomnhacnheo.fans`. Spec 9.2 says preview URLs are allowed too.
- Spec 9.1 describes a GitHub approval for web production; the workflows have none.
- Signed-in sessions cannot be revoked. This was accepted for now.
- Database backups are taken only before a migration, as far as this repository shows.
- `npm audit` reports high-severity issues in `ws`, pulled in by `wrangler` (the deploy tool).
- Checkboxes in tasks 06 and 07 are mostly unticked although the work has shipped.
