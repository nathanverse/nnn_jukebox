# Deploy: web

Workflows (run on GitHub, need `gh` authenticated):
- `.github/workflows/deploy-web.yml` ("Deploy web (staging)"): input `bump` = patch|minor|major. Tags latest `main` as `vX.Y.Z`, builds, deploys preview to Cloudflare Pages branch `staging`.
- `.github/workflows/promote-web.yml` ("Promote web (production)"): input `tag` (a web tag `vX.Y.Z`; backend `api-v*` tags are refused). Builds that tag, deploys to production (`main`).

Staging deploys the **remote** `main`, not local files. Local-only work is not deployed.

Never run a workflow without explicit user approval for that step, given in this chat. Both web workflows also use the `prod` environment (it holds the Cloudflare secrets), so each run then waits for the owner to approve it in GitHub. You cannot approve it.

Start runs, find the run id, watch in the background and report failures with the common steps in `SKILL.md`.

## Step 1: pre-deploy check (read-only, no deploy yet)

Run and collect findings:

1. `git status --short` and `git fetch origin main && git rev-list --left-right --count origin/main...HEAD`
   - Flag uncommitted changes in `web/`.
   - Flag local commits not on `origin/main` (they will NOT be deployed).
   - Flag if local is behind `origin/main` (informational).
2. In `web/`:
   - `package.json` and `package-lock.json` exist.
   - `npm ci` succeeds (lockfile in sync).
   - `npm run build` succeeds. Confirm `dist/` is non-empty.
   - Run `lint`, `typecheck`, `test` scripts only if they exist in `package.json`.
3. Quick suspect scan in `web/` (exclude `node_modules`, `dist`): committed `.env*` files or obvious secrets, leftover `console.log`/`debugger`, `TODO`/`FIXME` in changed files (`git diff origin/main --name-only -- web`).
4. `gh auth status` works; otherwise stop and tell user.

Report: a short pass/suspect list. Then ask the user:
- Approve staging deploy? 
- Which bump: patch (default), minor, or major? Show the current latest SemVer tag (`git tag -l 'v*.*.*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1`) and what the next tag would be.

Stop until the user approves. If checks failed hard (build fails), recommend not deploying and wait for the user's decision.

## Step 2: stage and wait

After approval:

```bash
BEFORE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
gh workflow run deploy-web.yml -f bump=<patch|minor|major>
```

Find the run just created (poll a few seconds; the run may take a moment to appear):

```bash
gh run list --workflow deploy-web.yml --event workflow_dispatch --limit 5 \
  --json databaseId,createdAt,status --jq "[.[] | select(.createdAt >= \"$BEFORE\")] | last | .databaseId"
```

Wait for completion with a blocking watch, run in the **background** (Bash `run_in_background: true`) so the session isn't blocked and you get notified on exit:

```bash
gh run watch <run-id> --exit-status --interval 10
```

A few seconds after the start, check the run once: `gh run view <run-id> --json status --jq .status`. If it is `waiting`, notify the owner (common steps) and give them the run link. Do the same for the promote run.

Do not poll in a loop. Wait for the background notification.

On finish:
- **Success**: get the tag and URLs.
  - Tag: `git fetch --tags -q && git tag -l 'v*.*.*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1` (cross-check with `gh run view <run-id> --log | grep "Staged"`).
  - Preview URL: `gh run view <run-id> --log | grep -oE 'https://[a-z0-9.-]+\.pages\.dev' | sort -u`. The unique per-deploy URL appears in the Wrangler output ("Deployment complete"). The stable staging alias is normally `https://staging.jukebox.pages.dev`.
  - Report tag + URLs.
- **Failure**: `gh run view <run-id> --log-failed | tail -40`. Report the failing step and the error message. Include the run URL (`gh run view <run-id> --json url --jq .url`). Do not retry automatically. Stop.

## Step 3: promote to production

After a successful stage, ask: "Promote `<tag>` to production?" Wait for explicit approval.

If approved, use the exact tag that was just staged (not a new bump):

```bash
BEFORE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
gh workflow run promote-web.yml -f tag=<tag>
```

Find the run id the same way (filter by `--workflow promote-web.yml`), then `gh run watch <run-id> --exit-status` in the background. Report success with the production URL (`https://jukebox.pages.dev`, plus any unique URL found in the logs) or the failure message from `--log-failed`.

If the user declines, stop and remind them the tag stays staged and can be promoted later by running the promote workflow with that tag.
