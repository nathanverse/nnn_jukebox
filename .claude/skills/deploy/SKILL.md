---
name: deploy
description: Deploy the web frontend (Cloudflare Pages) or the Go backend (DigitalOcean Droplet) through GitHub Actions, including backend rollback, and run production database migrations. Use when the user says "deploy web", "deploy frontend", "stage web", "promote web", "deploy backend", "deploy the api", "deploy the server" "roll back the backend", "migrate the database" or "run migrations".
---

# Deploy

Three targets, one flow. Everything runs in GitHub Actions through `gh`; this skill starts a run, watches it and reports. It never ships anything by itself.

| Target | Workflows | Details |
|---|---|---|
| Web (`/web`, Cloudflare Pages) | `deploy-web.yml` (stage) then `promote-web.yml` (production) | read `web.md` |
| Backend (`/backend`, Droplet) | `deploy-backend.yml` (one run, approval inside) | read `backend.md` |
| Database (`/backend/db`, Droplet) | `migrate-db.yml` (one run, approval inside) | read `database.md` |

Read the file for the target the user named. If it is unclear which target, ask.

## Rules

- A run deploys the **remote** `main` (or an existing tag), never local files. Say so when local work is uncommitted or unpushed.
- Never skip an approval. Web: the user approves each workflow start in this chat, then the run also waits for the `prod` environment in GitHub. Backend and database: the user approves the `prod` deployment in GitHub; you cannot and must not approve it.
- Never retry, re-run or cancel a failed run on your own. Report and stop.
- Never print secrets, env values, `SOPS_AGE_KEY` or `DEPLOY_SSH_KEY`.
- The "Never" section in `CLAUDE.md` always applies.

## Common steps

**Pre-flight (read-only)**

```bash
gh auth status                                   # if it fails, stop and tell the user
git status --short
git fetch origin main && git rev-list --left-right --count origin/main...HEAD
```

Flag uncommitted changes in the target directory, and local commits not on `origin/main` (they will not be deployed).

**Start a run and find its id**

```bash
BEFORE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
gh workflow run <workflow>.yml -f <input>=<value>
sleep 5
gh run list --workflow <workflow>.yml --event workflow_dispatch --limit 5 \
  --json databaseId,createdAt --jq "[.[] | select(.createdAt >= \"$BEFORE\")] | last | .databaseId"
```

If it prints nothing, wait a few seconds and run the `gh run list` again.

**Watch a run**

Run in the background (Bash `run_in_background: true`) so the session is not blocked, then wait for the notification. Do not poll in a loop yourself.

```bash
gh run watch <run-id> --exit-status --interval 10
```

**Notify the owner**

Every time a run or a next step needs the owner's approval, notify them without waiting to see whether they are away: a run waiting on the `prod` environment in GitHub, or a web step waiting for approval in this chat.

```bash
gh workflow run notify-owner.yml --ref main -f message="<what you need>" -f link="<run or session URL>"
```

The repository is public: no secrets or private details. Then say the same thing in the chat.

**On failure**

```bash
gh run view <run-id> --log-failed | tail -40
gh run view <run-id> --json url --jq .url
```

Report the failing step, the error and the run URL. Do not retry. Stop.
