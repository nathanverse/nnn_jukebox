# Task 06 — Backend: Onboarding (invite, register, login)

## Overview
Context: members join through a one-time invite link and then log in (`docs/spec-v1.md` 5.1 and 7). Production still runs the stub (`backend/cmd/stub`). The `members` and `invites` tables exist (migration 00002), so no migration is expected. The web pages are task 07.

Description: replace the stub with the real server, then add the first host, login and sessions, and invite links whose expiry the host sets.

## What to do
Ship step 1 on its own, so database access is proven in production before auth depends on it.

- [ ] **Real server:** new command that opens the SQLite database (`DB_PATH`, production `/var/lib/jukebox/jukebox.db`; `busy_timeout` and foreign keys on) and keeps `/healthz` and `/version`. Build it in `deploy-backend.yml` and `ci-backend.yml` instead of the stub. Check that the `jukebox` service can write the database
- [ ] **Passwords:** argon2id, with memory settings that fit the 512 MB Droplet
- [ ] **Tokens:** JWT signed with HS256, sent as `Authorization: Bearer`, no cookies. Access token 15 minutes, refresh token 30 days; neither can be used as the other. A refresh endpoint returns a new access token. No server-side revocation. Read the member's role from the database on each request
- [ ] **Login:** log in (returns both tokens), refresh and "who am I". Logging out only discards the tokens in the browser. Rate-limit login and register. A wrong username and a wrong password give the same error
- [ ] **Cross-origin:** CORS for `https://nhomnhacnheo.fans` only, allowing the `Authorization` header
- [ ] **Create invite (host only):** the host sends the expiry, 5 minutes by default, from 1 minute to 7 days. Return the token once; store only its SHA-256
- [ ] **Register:** check an invite token, then create the member (username, password, display name), consume the invite and return the tokens, all in one transaction
- [ ] **First host:** at start, if no host exists, create one from `HOST_USERNAME` and `HOST_PASSWORD` (hash the password; display name is the username). The host then logs in like any member. Changing these values later changes nothing
- [ ] **Config:** `DB_PATH` and `HOST_USERNAME` in `production.env`; `HOST_PASSWORD` and `JWT_SECRET` as sops secrets, values from the owner; every name in `backend/.env.example`
- [ ] **Tests:** expired and used links, two registrations on one link, a member calling a host-only endpoint, a refresh token used as an access token, restart after a host exists

Out of scope: revoking or listing invites (`invites.revoked_at` stays unused), password reset (stays in the spec, built later), promoting a member to host, removing members, login on Pages preview URLs.

## Outcomes
- The deployed server answers `/healthz` with `200` and uses the production database
- The first host exists after deploy, without SSH, and logs in on the normal login page
- A host can create an invite link with a chosen expiry, and one person can register with it once
- An expired or used token is refused and creates no member
- A member can log in and out, and stays signed in by refreshing for 30 days; a member cannot create invites
- No plain password or raw token is stored in the database or logged
