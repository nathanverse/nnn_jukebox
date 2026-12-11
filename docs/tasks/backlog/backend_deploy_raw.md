# Jukebox — deploy setup to-do

Goal: pushing a version tag (e.g. `v0.3.0`) deploys the frontend and backend. Your AI agent can cut the tag and watch the run; production still waits for your approval.

## 0. Decisions
- [ ] One tag deploys both apps: `v*` (e.g. `v0.1.0`)
- [ ] Keep human approval before production, even when the agent cuts the tag

## 1. Domain & DNS
- [ ] Buy the domain on Cloudflare Registrar
- [ ] Attach `jukebox.<domain>` to the Cloudflare Pages project
- [ ] Add DNS `A` record `api.<domain>` → Droplet IP ("DNS only" to start)
- [ ] Spotify dashboard: add redirect URI `https://api.<domain>/callback`

## 2. Frontend (Cloudflare Pages)
- [ ] Create React + Vite project in `web/`; check that `npm run build` produces `dist/`
- [ ] `npm install --save-dev wrangler`
- [ ] Create Pages project `jukebox` (Direct Upload, production branch `main`)
- [ ] Cloudflare API token with only **Cloudflare Pages: Edit**
- [ ] GitHub secrets: `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID`
- [ ] Read the API URL from a build env var (`VITE_API_URL`)

## 3. Backend server (DigitalOcean Droplet)
- [ ] Create the smallest Droplet (Ubuntu LTS, Singapore region)
- [ ] Create a `deploy` user; SSH keys only; disable password and root login
- [ ] Cloud Firewall: allow only 22, 80, 443
- [ ] Install Caddy; reverse proxy `api.<domain>` → `localhost:8080`
- [ ] systemd service `jukebox.service`
- [ ] Secrets in `/etc/jukebox/env` (chmod 600): Spotify client ID/secret, encryption key, session secret, host password
- [ ] SQLite data folder `/var/lib/jukebox`; turn on backups
- [ ] Release layout: `/opt/jukebox/releases/<tag>/` + `current` symlink (for rollback)
- [ ] Let `deploy` run only `systemctl restart jukebox` via sudo
- [ ] Add `/healthz` endpoint to the backend

## 4. Release workflow (GitHub Actions)
- [ ] Dedicated CI SSH key; public key on the Droplet
- [ ] GitHub secrets: `DEPLOY_SSH_KEY`, `DEPLOY_HOST`, `DEPLOY_KNOWN_HOSTS`
- [ ] GitHub Environment `production` with you as required reviewer (private repo needs a paid plan)g
- [ ] `release.yml` triggered on `push: tags: ['v*']`:
  - [ ] Test: `go test`, frontend lint/build
  - [ ] Build: Go linux binary (version = tag) + `web/dist`
  - [ ] Deploy frontend preview → print preview URL
  - [ ] Wait for approval (`production` environment)
  - [ ] Deploy backend: upload to new release folder, switch symlink, restart, check `/healthz`; switch back if it fails
  - [ ] Deploy frontend to production
  - [ ] Create a GitHub Release with notes
- [ ] `rollback.yml` (manual trigger, input: tag)
- [ ] Notify on success or failure

## 5. Agent setup
- [ ] Give the agent its own GitHub identity: fine-grained token (or GitHub App) for this repo only, with Contents read/write (push tags) and Actions read (watch runs). No admin rights, no approval rights
- [ ] Agent pushes tags with that token, not the workflow's `GITHUB_TOKEN` (tags pushed by `GITHUB_TOKEN` don't trigger workflows)
- [ ] Tag ruleset: only you and the agent can create `v*` tags; block deleting or moving them
- [ ] Production secrets (SSH key, Cloudflare token) live only in GitHub secrets, never with the agent
- [ ] Write `RELEASING.md` for the agent:
  - [ ] Versioning rule (semver) and preconditions (main green)
  - [ ] Commands: `git tag -a vX.Y.Z -m "..."`, `git push origin vX.Y.Z`
  - [ ] Watch the run: `gh run watch`; report the preview URL
  - [ ] Stop at the approval step; never approve
  - [ ] How to trigger a rollback
- [ ] Point the agent's instructions file (`AGENTS.md` / `CLAUDE.md`) to `RELEASING.md`

## 6. First run & operations
- [ ] Dry run: agent cuts `v0.1.0`; check the approval pause, the deploy and the health check
- [ ] Test a rollback
- [ ] Uptime check on `https://api.<domain>/healthz`
- [ ] Reminder before the Spotify connection expires (every 6 months)