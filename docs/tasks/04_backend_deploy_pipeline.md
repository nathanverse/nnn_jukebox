# Task 04 — Backend: Deploy pipeline for the Go server

## Overview
Context: task 02 put a stub Go server on the Droplet behind Caddy (`api.nhomnhacnheo.fans`), deployed by hand with `scp`. This task replaces the manual deploy with a GitHub Actions pipeline, modelled on the frontend flow in spec §9.1 (existing `.github/workflows/deploy-web.yml` and `promote-web.yml`). The owner works from Claude on web and mobile; `main` is protected, and the agent must never ship or merge on its own.

Description: a tag-driven build and deploy of the Go server. Pushing a tag `api-vX.Y.Z` builds a binary named after the tag, then pauses for the owner's approval (GitHub Environment `production`), then deploys it to the Droplet with a health check and automatic rollback. The Claude agent can start the deploy, watch the run, and tell the owner when it is waiting for approval. The agent cannot give the approval.

## What to do
- [ ] **Tags:** backend tags are `api-v*`, frontend tags are `web-v*`. Limit the existing web workflows to `web-v*` so a backend tag does not trigger them. Add a tag ruleset for `api-v*` so only the owner can create them
- [ ] **Version in the binary:** build with `-ldflags "-X main.version=<tag>"`; add `GET /version` to the stub returning the version string
- [ ] **CI on PRs** (`ci-backend.yml`): `go vet` and `go test` for `backend/`
- [ ] **Deploy workflow** (`deploy-backend.yml`), triggered by tag push `api-v*` and by `workflow_dispatch` with a `tag` input (used for manual rollback to an older tag):
  - [ ] Build job: check the tagged commit is on `main`; vet, test; build `GOOS=linux GOARCH=amd64`; name the binary `jukebox-api-vX.Y.Z`; upload as an artifact; print the tag and SHA in the run summary
  - [ ] Deploy job: `environment: production` (required reviewer = owner; allow deployments from `main`/tags only); download the artifact
  - [ ] Pin the Droplet host key in `known_hosts`; strict host key checking stays on
  - [ ] Upload the binary, run the deploy script on the Droplet, then check `https://api.nhomnhacnheo.fans/healthz` returns `200` and `/version` equals the tag
  - [ ] On a failed check, the Droplet is left on the last good release and the job fails
- [ ] **Droplet layout:** `/opt/jukebox/releases/jukebox-api-vX.Y.Z`, symlink `current` (what systemd runs), symlink `good` (last release that passed its health check, moved only after a passing check). Change `jukebox.service` to `ExecStart=/opt/jukebox/current`. Keep the last 5 releases, prune older ones
- [ ] **Deploy script on the Droplet** (root-owned, run through a narrow `sudoers` rule or an SSH forced command): install the binary into `releases/`, repoint `current`, restart `jukebox`, roll back to `good` on failure
- [ ] **Deploy user:** create `deploy` (no general sudo, no shell beyond the deploy script, not in the `jukebox` group). New ed25519 key pair: public key in its `authorized_keys`, private key stored as a `production` **environment** secret (not a repo secret)
- [ ] **Env and secrets:** secrets stay in `/etc/jukebox/env` on the Droplet (`root:jukebox`, mode `640`); CI never sees them. Add `backend/.env.example` listing every variable name (no values). The app exits with a clear message if a required variable is missing; the deploy script checks the names in `.env.example` against `/etc/jukebox/env` before switching `current` (names only, never print values)
- [ ] **Agent flow (Claude web/mobile):** add to the repo `CLAUDE.md` and `.claude/settings.json`:
  - [ ] the agent starts a deploy by pushing the tag or running `gh workflow run deploy-backend.yml`, and watches the run with `gh run watch`
  - [ ] when the build job finishes and the deploy job is waiting, the agent tells the owner (run link, tag, SHA) and asks for approval; the owner approves in GitHub (web or mobile app)
  - [ ] `gh workflow run`, tag pushes and `gh run rerun` are set to `ask` so every deploy start needs the owner's tap
  - [ ] verify the cloud session can start workflows (needs Actions: write); if not, use the tag-push trigger only
- [ ] **Test:** deploy `api-v0.1.0` end to end; deploy a build that fails its health check and confirm it rolls back; run the manual rollback with `workflow_dispatch`
- [ ] Out of scope: the real backend code, database, Spotify secrets, Docker, secret managers, deploy notifications, automatic deploys on merge

## Outcomes
- Pushing tag `api-v0.1.0` builds `jukebox-api-v0.1.0` and the run stops at the `production` approval
- Nothing reaches the Droplet before the owner approves; the agent cannot approve
- After approval, `curl https://api.nhomnhacnheo.fans/version` returns `v0.1.0`
- A release that fails its health check is rolled back automatically: `current` points at the previous `good` release and `/healthz` still returns `200`
- `workflow_dispatch` with an older tag re-deploys it through the same approval step
- Frontend tags (`web-v*`) do not trigger the backend workflow, and backend tags (`api-v*`) do not trigger the web workflows
- From Claude web or mobile: asking "deploy the backend" starts the run, and the agent reports when it is waiting for approval and asks the owner to approve
- No secret values appear in the repo, in workflow logs or in any Claude session; the `deploy` user cannot read `/etc/jukebox/env`
