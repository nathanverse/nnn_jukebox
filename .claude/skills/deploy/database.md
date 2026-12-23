# Migrate: database

Workflow: `.github/workflows/migrate-db.yml` ("Migrate database"). Design: `docs/tasks/05_backend_db_migration_pipeline.md`.

No inputs. It applies the pending files in `backend/db/migrations` on the remote `main`.

One run does: build the migrator -> **waits for the owner to approve the `prod` environment in GitHub** -> back up the database on the Droplet -> apply -> health check. The app keeps running.

## Step 1: pre-flight

Run the common pre-flight, then:

```bash
go -C backend test ./db/...
git log --oneline -5 origin/main -- backend/db/migrations
```

Tell the owner about migrations that are local only: they will not run.

## Step 2: start

```bash
gh workflow run migrate-db.yml --ref main
```

Find the run id (common steps).

## Step 3: wait for the approval gate

Run this in the background:

```bash
RUN=<run-id>
while true; do
  S=$(gh run view "$RUN" --json status,jobs --jq '.status + " " + ((.jobs[] | select(.name=="migrate") | .status) // "pending")')
  case "$S" in
    *" waiting")    echo "WAITING"; exit 0 ;;
    "completed "*)  echo "ENDED: $S"; exit 1 ;;
  esac
  sleep 15
done
```

- **ENDED**: follow "On failure" (common steps) and stop.
- **WAITING**: notify the owner (common steps), get `gh run view "$RUN" --json url,headSha`, then tell the owner the run link, commit SHA and migration file names, ask them to read the SQL in the run summary and approve the `prod` deployment in GitHub. Do not approve it, re-run or cancel it.

## Step 4: watch

```bash
gh run watch <run-id> --exit-status --interval 10
```

- **Success**: report the "applied" lines from `gh run view <run-id> --log` and confirm `https://api.nhomnhacnheo.fans/healthz` returns `200`.
- **Failure**: report the output, including the backup path. A failed file leaves no partial change; earlier files in the run stay applied. Do not retry and do not restore anything.
