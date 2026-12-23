# Task 05 — Backend: Database migration pipeline with goose

## Overview
Context: task 04 deploys the Go server to the Droplet (512 MB RAM). The app's database is SQLite on the Droplet, and schema changes have no pipeline. Migrations ship first, on their own, and app development that needs the schema follows. The owner works from Claude on web and mobile; the agent must never change production on its own.

Description: a manually dispatched GitHub Actions workflow, `migrate-db.yml`, that applies the [goose](https://github.com/pressly/goose) migrations on `main` to the production database. The workflow builds a small Go binary, `jukebox-migrate`, with the SQL files embedded, and pauses for the owner's approval (GitHub Environment `prod`) before anything reaches the Droplet. The agent can start the run and watch it; only the owner can approve it. The app keeps running during a migration. goose is used instead of Flyway to avoid running a JVM on the server.

## What to do
- [ ] **Migration files:** `backend/db/migrations/<5-digit n>_<snake_case>.sql`, with `-- +goose Up` and no down section. Forward only: an applied file is never edited, renamed or deleted (goose stores version numbers, not checksums, so an edit is silently ignored); a fix is a new version. No `NO TRANSACTION` migrations. Each migration must keep the currently deployed app working: add first, drop or rename only after no deployed code uses it. Add `00001_...` as a small first migration
- [ ] **Migrator:** package `backend/db` embeds `migrations/*.sql` (`embed.FS`), and `backend/cmd/migrate` runs it and uses the goose provider with a CGO-free SQLite driver. It takes the database path, sets `busy_timeout`, applies pending versions, and prints the applied and current versions. Out-of-order versions stay an error (goose default)
- [ ] **CI on PRs:** when `backend/db/**` changes, run the migrator against an empty SQLite file, and fail if a migration file already on `main` was changed, renamed or removed
- [ ] **Workflow** (`migrate-db.yml`), triggered only by `workflow_dispatch`, no inputs (no custom SQL, path or ref):
  - [ ] Build job: fail unless the ref is `refs/heads/main`; build `jukebox-migrate` for `linux/amd64` at the run's SHA; upload as an artifact; print the SHA, file names and SQL in the run summary, so the owner can read them before approving
  - [ ] Migrate job: `environment: prod` (same required reviewer as deploys); pinned host key, strict checking; stream the binary over SSH stdin; print the script's output (no data or secrets) in the run summary
- [ ] **Restricted SSH user** `migrate`, set up like `deploy` in task 04: locked password, no shell, no TTY, no forwarding, `ForceCommand` to the script below, `sudoers` allows only that script. New ed25519 key; private key stored as the `prod` environment secret `MIGRATE_SSH_KEY`
- [ ] **Script on the Droplet** (`/usr/local/sbin/jukebox-migrate`, `root:root`, `755`, committed and reviewed). No arguments from the caller:
  - [ ] Read the binary from stdin into a root-owned temp directory
  - [ ] Take a lock shared with `jukebox-deploy`, so a deploy and a migration never run at once
  - [ ] Back up the database with `sqlite3 .backup` (safe while the app runs); stop if the backup fails
  - [ ] Run the migrator as the database file's owner, never root. Do not stop `jukebox`
  - [ ] Check `/healthz` afterwards and exit non-zero if the migration or the check failed
  - [ ] Keep the last 5 backups, readable only by root and the database owner. A backup is restored by hand only
- [ ] **One-time server setup:** two local, uncommitted scripts in `backend/deploy/local/`: `setup-sqlite.sh` (`sqlite3`, database in WAL mode, backup directory, service access) and `setup-migrate.sh` (user, `sshd` block, `sudoers`, script)
- [ ] **Agent flow:** add `database` as a target of the `deploy` skill: `gh workflow run migrate-db.yml --ref main`, watch, then give the owner the run link, SHA and file list and ask them to approve in GitHub. Update `CLAUDE.md` with the migration rules (forward only; the agent never runs SQL or the migrator against production)
- [ ] **Test:** apply `00001` end to end; push a broken migration through and confirm it rolls back, the job fails and `/healthz` still returns `200` (fix the file with a new commit, allowed because it was never applied)
- [ ] Out of scope: app code that uses the database, down migrations, automatic restore, off-server backups, running migrations automatically on merge or during app deploy

## Outcomes
- From Claude web or mobile, asking "migrate the database" starts the run, and the agent reports that it is waiting for approval
- Nothing reaches the Droplet before the owner approves; the agent cannot approve
- A run from any branch other than `main` fails without touching the Droplet
- After approval, pending migrations are applied and recorded in `goose_db_version`; a second run applies nothing
- A failed migration file leaves no partial change (earlier files in the same run stay applied) and the job fails
- The app stays up during a migration
- The `migrate` SSH key can do nothing on the Droplet except run `jukebox-migrate`

## Decisions
- The database is new: `/var/lib/jukebox/jukebox.db`, owned by `jukebox`; the app and the migrator run as that user

## Core tables
`00002_create_core_tables.sql` holds `members`, `invites`, `password_resets`, `weeks`, `week_images`, `picks` and `spotify_connection`. `00003_create_jukebox_state.sql` holds `jukebox_state`, inserted enabled and `idle`. The behaviour behind them is in `docs/spec-v1.md`.

### Still open (playback code and app settings, no table change expected)
- [ ] How the backend learns the player state: asking Spotify (spec 5.6), reports from the listener's browser, or both
- [ ] Heartbeat timeout (open question 1d), random strategy (2), pick limit per member (4), invite and reset link expiry (7), image count and size limits (1a)
