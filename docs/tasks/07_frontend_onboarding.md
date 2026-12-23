# Task 07 — Frontend: Onboarding pages

## Overview
Context: members join through a one-time invite link and then log in (`docs/spec-v1.md` 5.1). The API is task 06. `web/` is still a placeholder page. Follow `docs/design/DESIGN.md`.

Description: the register and login pages, and a host control that creates an invite link.

## What to do
- [ ] **Register page:** username, password and display name. The token travels in the URL fragment (`/register#<token>`), so it stays out of server logs. An expired or used link shows an error and no form
- [ ] **Login page**, and log out
- [ ] **Session:** keep the access token in memory and the refresh token in `localStorage`; refresh when the access token expires; send signed-out visitors to the login page. Log out discards both
- [ ] **Invite control (hosts only):** pick the expiry (5 minutes by default, up to 7 days), create the link, copy it, and show when it expires

Out of scope: a list of invites, revoking, password reset, the jukebox page.

## Outcomes
- A new person opens a valid link, registers and is signed in
- A returning member can log in and out
- A host creates a link with a chosen expiry and copies it; members do not see the control
- An expired or used link shows an error and no form
