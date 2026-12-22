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

## Open for discussion: the rest of the tables
`00002_create_core_tables.sql` holds the settled tables: `members`, `invites`, `password_resets`, `weeks`, `week_images`, `picks`, `spotify_connection`. To complete the set, `jukebox_state` needs a later migration.

### `jukebox_state` (not created yet)
Draft columns (spec 8.1): `enabled`, `playback_status`, `active_member_id`, `current_track_uri`, `last_position_ms`, `device_id`, `updated_at`. It must hold at most one row.

- [ ] **Status values:** the draft has `idle` and `playing`. Spec 5.6 also pauses on an outside takeover. Proposal: add `paused` (listener pressed Pause) and `interrupted` (someone outside the app took over), so the page knows which message to show
- [ ] **Queued song:** proposal: add `next_track_uri`, so that after a backend restart the queued song is not mistaken for an outside takeover
- [ ] **Heartbeat:** proposal: add `last_heartbeat_at` for the 30-second idle timeout (spec 5.5.1; open question 1d asks whether 30 seconds is right)
- [ ] **Disabled means idle:** proposal: a CHECK that `playback_status` is `idle` while disabled (spec 5.4)
- [ ] **First row:** does the migration insert it (and is the jukebox then enabled or disabled), or does the app?
- [ ] **How the backend learns the player state:** asking Spotify every few seconds (spec 5.6), reports from the listener's browser, or both. This is playback code; the columns are expected to be the same either way

### Already decided
- The same song at most once per week
- Several hosts allowed. The owner adds the first one by hand with their own script; hosts promote others
- No member removal in v1
- When every pick has played, clear `played_at` and start over
- `week_images` stores `image_url`
- Password reset: a host makes a link for one member, and it can reset only that member's password

### Follow-ups outside the schema
- [ ] Update `docs/spec-v1.md` for the decisions above (8.1 and section 10)
- [ ] Pick limit per member, random strategy (open question 2), invite and reset link expiry, image count and size limits: app code, no table change expected
