# Task 06 — Backend: Onboarding (invite, register, login)

## Overview
Context: members join through a one-time invite link and then log in (`docs/spec-v1.md` 5.1 and 7). Production still runs the stub (`backend/cmd/stub`). The `members` and `invites` tables exist (migration 00002), so no migration is expected. The web pages are task 07.

Description: replace the stub with the real server, then add the first host, login and sessions, and invite links whose expiry the host sets.

## What to do
Ship step 1 on its own, so database access is proven in production before auth depends on it.

- [ ] **Real server:** new command that opens the SQLite database (`DB_PATH`, production `/var/lib/jukebox/jukebox.db`; `busy_timeout` and foreign keys on) and keeps `/healthz` and `/version`. Build it in `deploy-backend.yml` and `ci-backend.yml` instead of the stub. Check that the `jukebox` service can write the database
- [ ] **Passwords:** argon2id, with memory settings that fit the 512 MB Droplet
- [ ] **Sessions:** signed cookie, 30 days, `HttpOnly; Secure; SameSite=Lax`. Read the member's role from the database on each request
- [ ] **Login:** log in, log out and "who am I". Rate-limit login and register. A wrong username and a wrong password give the same error
- [ ] **Cross-origin:** CORS with credentials for `https://nhomnhacnheo.fans` only; refuse state-changing requests from any other origin
- [ ] **Create invite (host only):** the host sends the expiry, 5 minutes by default, from 1 minute to 7 days. Return the token once; store only its SHA-256
- [ ] **Register:** check an invite token, then create the member (username, password, display name), consume the invite and sign them in, all in one transaction
- [ ] **First host:** while no host exists, registering with a setup token creates one. The owner makes the random token on their own machine and commits only its SHA-256 (`SETUP_TOKEN_SHA256`) to `backend/env/production.env`
- [ ] **Config:** `DB_PATH` and `SETUP_TOKEN_SHA256` in `production.env`; `SESSION_KEY` as a sops secret, value from the owner; every name in `backend/.env.example`
- [ ] **Tests:** expired and used links, two registrations on one link, a member calling a host-only endpoint, setup token after a host exists

Out of scope: revoking or listing invites (`invites.revoked_at` stays unused), password reset (stays in the spec, built later), promoting a member to host, removing members, sessions on Pages preview URLs.

## Outcomes
- The deployed server answers `/healthz` with `200` and uses the production database
- The owner can create the first host without SSH, and the setup token stops working once a host exists
- A host can create an invite link with a chosen expiry, and one person can register with it once
- An expired or used token is refused and creates no member
- A member can log in and out; a member cannot create invites
- No password or raw token is stored or logged
