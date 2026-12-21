# Task 03 — Frontend: Serve the Pages project on the apex domain

## Overview
Context: the frontend is a Cloudflare Pages project (`jukebox`, Direct Upload) and `nhomnhacnheo.fans` is registered and hosted on Cloudflare, so the domain is already in the same account. Task 02 put the API on `api.nhomnhacnheo.fans` (DNS only, grey cloud). Spec §9.2 currently says the frontend lives at `jukebox.<domain>`; this task uses the apex instead.

Description: attach `nhomnhacnheo.fans` as a custom domain of the Pages project, so the app loads at `https://nhomnhacnheo.fans`. Optionally redirect `www` to the apex.

## What to do
- [x] Make sure the `jukebox` Pages project has at least one production deployment
- [x] Pages project → Custom domains → Set up a custom domain → `nhomnhacnheo.fans` → Activate domain
  - [x] If it errors because an `A`, `AAAA` or `CNAME` record already exists for the apex, delete that record first, then retry
  - [x] Wait until the status is `Active` (certificate is issued automatically)
- [x] Optional: redirect `www` to the apex (skip this, and add no `www` record, if nobody needs `www`)
  - [x] DNS → add `CNAME` `www` → `nhomnhacnheo.fans`, **Proxied** (orange cloud)
  - [x] Rules → Redirect Rules → create rule: hostname equals `www.nhomnhacnheo.fans`, dynamic redirect to `concat("https://nhomnhacnheo.fans", http.request.uri.path)`, status `301`, preserve query string
- [x] Update spec `docs/spec-v1.md` §9.2: frontend at the apex instead of `jukebox.<domain>`
- [x] Note for the backend (separate task): CORS must allow origin `https://nhomnhacnheo.fans` plus the Pages preview URLs. Session cookies can use `SameSite=Lax; Secure; HttpOnly`, because apex and `api.` share the same site. `SameSite=None` is only needed for `*.pages.dev` previews
- Out of scope: backend CORS and cookie code, CI/CD changes, the `api` record (must stay DNS only)

## Outcomes
- `curl -I https://nhomnhacnheo.fans` returns `200` with a valid TLS certificate (no `-k`)
- The app loads in a browser at `https://nhomnhacnheo.fans`
- The `api.nhomnhacnheo.fans` record is still DNS only and `https://api.nhomnhacnheo.fans/healthz` still returns `200`
- If `www` was set up: `curl -I https://www.nhomnhacnheo.fans/foo` returns `301` with `location: https://nhomnhacnheo.fans/foo`
- Spec §9.2 names the apex as the frontend address
