# Deploy: web

Workflows (run on GitHub, need `gh` authenticated):
- `.github/workflows/deploy-web.yml` ("Deploy web (staging)"): input `bump` = patch|minor|major. Tags latest `main` as `vX.Y.Z`, builds, deploys preview to Cloudflare Pages branch `staging`.
- `.github/workflows/promote-web.yml` ("Promote web (production)"): input `tag` (a web tag `vX.Y.Z`; backend `api-v*` tags are refused). Builds that tag, deploys to production (`main`).

Staging deploys the **remote** `main`, not local files. Local-only work is not deployed.

A request to deploy the web covers the whole flow: check, stage, verify, promote. Do not ask in chat between the steps. Staging runs without approval (`staging` environment). The promote run waits for the owner to approve the `prod` environment in GitHub; you cannot approve it. If the user asked only to stage, stop after step 2.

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

Report a short pass/suspect list, the bump (patch unless the user named another) and the next tag. The latest tag is `git tag -l 'v*.*.*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1`.

Go on to step 2 when all checks pass. If a check fails, or uncommitted or unmerged work in `web/` would be left out, stop and ask the user.

## Step 2: stage and verify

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

Do not poll in a loop. Wait for the background notification.

On finish:
- **Success**: the run also checked that the preview serves the new build. Confirm that the staged commit is the `origin/main` you checked (`gh run view <run-id> --json headSha --jq .headSha`), then get the tag and URLs.
  - Tag: `git fetch --tags -q && git tag -l 'v*.*.*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1` (cross-check with `gh run view <run-id> --log | grep "Staged"`).
  - Preview URL: `gh run view <run-id> --log | grep -oE 'https://[a-z0-9.-]+\.pages\.dev' | sort -u`. The unique per-deploy URL appears in the Wrangler output ("Deployment complete"). The stable staging alias is normally `https://staging.jukebox-6xr.pages.dev`.
  - Report tag + URLs and go on to step 3.
- **Failure**: `gh run view <run-id> --log-failed | tail -40`. Report the failing step and the error message. Include the run URL (`gh run view <run-id> --json url --jq .url`). Do not retry automatically. Stop.

## Step 3: promote to production

Start it as soon as staging is verified, with the exact tag that was just staged (not a new bump). Never promote after a failed stage.

```bash
BEFORE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
gh workflow run promote-web.yml -f tag=<tag>
```

Find the run id the same way (filter by `--workflow promote-web.yml`). A few seconds later check it once with `gh run view <run-id> --json status --jq .status`. If it is `waiting`, notify the owner (common steps) and give them the run link and the preview URL. Then watch it in the background with `gh run watch <run-id> --exit-status`.

Report success with the live URL (`https://nhomnhacnheo.fans`, plus any unique URL found in the logs) or the failure message from `--log-failed`.

If the owner rejects the run, nothing changes on the live site. The tag stays staged and can be promoted later by running the promote workflow with it.
