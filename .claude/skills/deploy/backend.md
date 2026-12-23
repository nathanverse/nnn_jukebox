# Deploy: backend

Workflow: `.github/workflows/deploy-backend.yml` ("Deploy backend"). Design: `docs/tasks/04_backend_deploy_pipeline.md`.

Inputs:
- `bump` = patch | minor | major: new release from `main`. The tag `api-vX.Y.Z` is created by the workflow after a confirmed deploy.
- `tag` = an existing `api-vX.Y.Z`: re-deploy that tag (rollback). It goes through the same approval.

One run does: build (vet, test, build) -> **waits for the owner to approve the `prod` environment in GitHub** -> deploy to the Droplet -> health check -> roll back automatically if it fails.

Starting the run needs no extra prompt here: nothing reaches the Droplet until the owner approves in GitHub.

## Step 1: pre-flight

Run the common pre-flight. Then, from `backend/`:

```bash
go -C backend vet ./... && go -C backend test ./... && go -C backend build ./...
```

Report anything suspect (failing checks, unpushed commits, uncommitted changes in `backend/`). If a check fails hard, recommend not deploying and wait for the owner's decision.

Decide the input:
- "deploy the backend": `bump=patch` unless the owner named another bump. State the bump you use.
- "roll back" / "deploy api-vX.Y.Z": `tag=<that tag>`. Check it exists: `git ls-remote --tags origin 'api-v*'`.

## Step 2: start

```bash
gh workflow run deploy-backend.yml -f bump=<patch|minor|major>     # new release
gh workflow run deploy-backend.yml -f tag=api-vX.Y.Z               # rollback
```

Find the run id (common steps).

## Step 3: wait for the approval gate

Run this in the background. It exits when the deploy job is waiting for approval, or when the run ends first (for example the build failed):

```bash
RUN=<run-id>
while true; do
  S=$(gh run view "$RUN" --json status,jobs --jq '.status + " " + ((.jobs[] | select(.name=="deploy") | .status) // "pending")')
  case "$S" in
    *" waiting")    echo "WAITING"; exit 0 ;;
    "completed "*)  echo "ENDED: $S"; exit 1 ;;
  esac
  sleep 15
done
```

- **ENDED**: the run finished without reaching approval. Follow "On failure" (common steps) and stop.
- **WAITING**: notify the owner (common steps), then get the details and tell them:

  ```bash
  gh run view "$RUN" --json url --jq .url
  gh run view "$RUN" --log --job "$(gh run view "$RUN" --json jobs --jq '.jobs[] | select(.name=="build") | .databaseId')" | grep 'Resolved tag'
  ```

  Message to the owner: run link, tag, commit SHA, and "approve the `prod` deployment in GitHub (web or mobile app), then tell me". Do not approve it yourself, and do not re-run or cancel the run to get past the wait.

## Step 4: watch the deploy

Once the owner says it is approved, watch to the end in the background:

```bash
gh run watch <run-id> --exit-status --interval 10
```

- **Success**: confirm from outside, then report the tag and that it is live:

  ```bash
  curl -fsS https://api.nhomnhacnheo.fans/version
  curl -fsS -o /dev/null -w '%{http_code}\n' https://api.nhomnhacnheo.fans/healthz
  ```

  `/version` must equal the tag, `/healthz` must be `200`.
- **Failure**: the workflow rolls back by itself. Follow "On failure" (common steps), say which step failed, and state that the Droplet is back on the last good release. Confirm with the same two `curl` commands. Do not retry.

If the owner declines or the approval is rejected, the run ends with nothing deployed. Report that.
