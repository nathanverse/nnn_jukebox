# Jukebox

## Deploying

Web and backend deploys go through the `deploy` skill (`.claude/skills/deploy/`): it starts the GitHub Actions run, watches it and reports. Backend pipeline design: `docs/tasks/04_backend_deploy_pipeline.md`.

Web staging needs no approval: stage, verify, then start the promote without asking. The web promote and the backend deploy stop at a GitHub approval (`prod` environment). Tell the owner when it is waiting (run link, tag, SHA) and ask them to approve in GitHub, web or mobile app. You cannot approve it.

## Database migrations

Migrations go through the `deploy` skill (`migrate-db.yml`, same `prod` approval). Design: `docs/tasks/05_backend_db_migration_pipeline.md`.

- Files: `backend/db/migrations/00002_add_weeks.sql` (next number), starting with `-- +goose Up`.
- Forward only. Never edit, rename or delete a file that is on `main`; add a new one.
- Keep the deployed app working: add first, drop or rename only after no deployed code uses it.
- Never run SQL or the migrator against production yourself.
- Start the run with `gh workflow run migrate-db.yml --ref main`. Only if that command fails, start it with `gh api -X POST repos/nathanverse/nnn_jukebox/actions/workflows/migrate-db.yml/dispatches -f ref=main`.

## Frontend

Any change to what `web/` shows goes through the `frontend-dev` skill (`.claude/skills/frontend-dev/`): the owner reviews screenshots and approves before you implement.

## Git and pull requests

Open PRs with `gh pr create` and read them with `gh pr view`. Claude cloud sessions block GraphQL, so there use `gh api repos/nathanverse/nnn_jukebox/pulls`. Merging pull requests and approving deployments are the owner's alone. Run git and `gh` commands one per call, not chained.

Every development PR also updates `docs/state/app_state.md`: an overview of what is implemented and what should come next.

A PR that ships or changes a feature also updates the public release page, `web/src/Releases.tsx`: Vietnamese, business terms, no promised dates, and its "Cập nhật ngày" date. It is a visible change, so the `frontend-dev` screenshot review applies.

## Notifying the owner

Start `notify-owner.yml` in either case:

- a deploy or migration needs the owner's approval: always;
- you need the owner's confirmation and they seem to be away. Treat them as away when a background task, scheduled task or GitHub event woke you rather than their message, or when you are asking after a long stretch of work they have not replied during.


```bash
gh workflow run notify-owner.yml --ref main -f message="<what you need>" -f link="<PR, run or session URL>"
```

The repository is public, so put no secrets or private details in either field. Then ask the same question in the session. Only an answer in the session counts: a comment on the issue is not approval.

## Never

- Push, create or delete `api-v*` tags. Only the deploy workflow creates them.
- `ssh` or `scp` to the Droplet, or touch `jukebox-deploy`, `jukebox-migrate`, the database, systemd or `/etc/jukebox`, unless the owner explicitly asks for that specific action in this session. Even then, show the exact command and wait for their approval before running it. In Claude web and mobile sessions, treat this as never.
- Decrypt, print or edit `backend/env/secrets/*.enc`, or ask for or store an age private key.
- Print environment values, `SOPS_AGE_KEY`, `DEPLOY_SSH_KEY` or `MIGRATE_SSH_KEY`.
- Approve, re-run or cancel a deploy run to get past its approval.

## Backend environment variables

- Non-secret config: edit `backend/env/production.env`.
- A secret: one sops file per variable at `backend/env/secrets/NAME.enc`. You can only write one by encrypting to the public keys in `.sops.yaml`; you cannot read any of them:

  ```bash
  printf 'NAME=%s\n' "$VALUE" | sops -e --input-type dotenv --output-type dotenv /dev/stdin > backend/env/secrets/NAME.enc
  ```

  The value must come from the owner. Do not echo it back.
- Add every new variable name to `backend/.env.example`; the deploy refuses a release whose env file lacks one.
- Env changes go through a PR to `main` and reach the server only with the next deploy, after the owner approves it.
