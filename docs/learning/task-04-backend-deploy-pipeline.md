# How the backend deploy pipeline works (task 04)

- [ ] Learned

## Context

Task 04 replaced hand-copying the Go binary to the Droplet with a GitHub Actions pipeline. Everything in this note exists in the repo or on the server because of that task.

What you do: run `gh workflow run deploy-backend.yml -f bump=patch` (or ask the Claude agent to). The run builds the binary, stops until you approve in GitHub, deploys to the Droplet, checks it is healthy, and rolls back by itself if it is not.

Where things live:

| What | Where |
|---|---|
| Deploy workflow | `.github/workflows/deploy-backend.yml` |
| PR checks | `.github/workflows/ci-backend.yml` |
| Server-side deploy script | `backend/deploy/jukebox-deploy` (installed to `/usr/local/sbin/jukebox-deploy` on the Droplet) |
| One-time server setup (local only, gitignored) | `backend/deploy/local/setup.sh` |
| Env config and secrets | `backend/env/production.env`, `backend/env/secrets/*.enc`, `backend/.env.example`, `.sops.yaml` |
| Agent rules | `CLAUDE.md`, `.claude/skills/deploy/`, `.claude/settings.json` |
| Design and checklist | `docs/tasks/04_backend_deploy_pipeline.md` |

## Description

### 1. The flow, step by step

1. **Dispatch.** `workflow_dispatch` with `bump` (new release from `main`) or `tag` (re-deploy an existing tag, i.e. rollback). There is no tag-push trigger.
2. **Build job.** Resolves the tag (next `api-vX.Y.Z` from the latest tag plus `bump`), checks the commit is on `main`, runs `go vet` and `go test -race`, builds `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` with `-ldflags "-X main.version=<tag>"`, uploads the binary as an artifact.
3. **Approval.** The deploy job has `environment: prod`. GitHub pauses it until a required reviewer approves. No runner and no secrets are used while it waits.
4. **Deploy job.** Checks out the same commit, downloads the artifact, builds the env file (plain `production.env` plus every decrypted `secrets/*.enc`, values masked in logs), sets up SSH with a pinned host key, then streams a tar (binary, env file, `.env.example`) over SSH to `jukebox-deploy deploy TAG`.
5. **Server `deploy`.** Validates the tag and the tar, checks every name in `.env.example` exists in the env file, installs the files, points `current` and `env` at the new release, restarts the service, and polls the local `/healthz` and `/version` for about 30 seconds. If that fails it switches back to `good` by itself and exits 1.
6. **Public check.** The workflow curls `https://api.nhomnhacnheo.fans/healthz` and `/version` through Caddy and TLS, with retries. `/version` must equal the tag.
7. **Confirm.** `jukebox-deploy confirm TAG` moves `good` to this release and prunes old ones (keeps 5).
8. **Tag.** For a new release, the workflow creates and pushes the `api-vX.Y.Z` tag, only now, after a confirmed deploy.
9. **Rollback.** If anything after `deploy` fails, the last step runs `jukebox-deploy rollback`.

### 2. Server layout and why `good` exists

```
/opt/jukebox/releases/jukebox-api-vX.Y.Z   binary, root:jukebox 750
/opt/jukebox/current  -> a release          what systemd runs
/opt/jukebox/good     -> a release          last release that passed BOTH health checks
/etc/jukebox/envs/api-vX.Y.Z.env            env for that release, root:root 600
/etc/jukebox/env      -> an env file        what systemd loads (moves with current)
/etc/jukebox/good-env -> an env file        env of the good release
```

- `current`/`env` and `good`/`good-env` always move together, so an old binary is never started with a newer env.
- `good` moves only in `confirm`, after the public check. If it moved earlier, a failed public check could not roll back to anything.
- Symlinks are switched with `ln -sfn` to a temp name and `mv -T`, which is atomic.

### 3. Subcommands and why the script runs as root

`jukebox-deploy` has three subcommands (a subcommand is the word after the program name, like `git push`): `deploy TAG`, `confirm TAG`, `rollback`. Anything else is refused.

It runs as root because it writes root-owned files, repoints symlinks and restarts a system service. The `deploy` user can do none of that itself. The script is the only door, so it validates strictly: tag regex, size-limited upload, tar must hold exactly three regular files, no `eval`, every variable quoted, names only (never values) in output.

### 4. The deploy user and the SSH chain

```
GitHub runner --ssh--> deploy user --sudo (one rule)--> jukebox-deploy (root)
```

- `deploy` has no password and no TTY. In `sshd_config`, `Match User deploy` sets `ForceCommand sudo /usr/local/sbin/jukebox-deploy`, so whatever the client asks for arrives as `$SSH_ORIGINAL_COMMAND`, and the script splits it on whitespace only.
- `authorized_keys` has the `restrict` prefix (no forwarding, no PTY).
- `/etc/sudoers.d/deploy` allows exactly that one script and keeps `SSH_ORIGINAL_COMMAND` through `sudo` (`env_keep`), because sudo clears the environment by default.
- ForceCommand runs through the user's login shell, so `deploy` has `/bin/bash`, not `nologin`. It still cannot get a shell, because the forced command replaces whatever it asks for.
- Why not SSH as root or as `vu`: a leaked CI key would then be a full server takeover. With `deploy`, a leaked key can only ask for the three subcommands.
- The deploy key pair: public half on the server, private half only in the `prod` environment secret `DEPLOY_SSH_KEY`.
- Host key pinning: the workflow writes `known_hosts` from the variable `DROPLET_HOST_KEY` and uses `StrictHostKeyChecking yes`. The fingerprint was verified two ways (network scan vs the server's own file) before saving it.

### 5. Env vars and secrets

- `systemd` reads `EnvironmentFile=` as root, then drops to `User=jukebox`. The app only inherits env vars and never opens the file, so the file can be `root:root 600`.
- Non-secret config: `backend/env/production.env`. Secrets: one sops file per variable, `backend/env/secrets/NAME.enc`, in dotenv format (the name stays readable, the value is encrypted).
- **sops** is the tool that encrypts the values inside a file. **age** is the encryption it uses here. Public-key encryption: anyone with the public keys can encrypt, only the private key holder can decrypt.
- Two recipients in `.sops.yaml`: your key (private key on your machine) and the CI key (private key in the `prod` secret `SOPS_AGE_KEY`). The Droplet has no age key. The runner decrypts only after approval and ships the plain env file to the server over SSH.
- The agent can write a secret (encrypt to the two public keys) but cannot read any. Env is versioned with the tag, so a rollback ships the old env with the old binary.
- Rule of thumb for changes: add a variable first, then deploy. Remove a variable only in a later release, after nothing uses it, or a rollback would start the old binary without it.
- The keys here are post-quantum age keys (`age1pq1...`). `sops v3.9.0` could not parse them; `v3.13.3` can. The workflow pins `v3.13.3`.

### 6. GitHub settings that are not in the repo

- **Environment `prod`:** required reviewer (the approval gate, "Prevent self-review" off), deployment branches limited to `main`, secrets `DEPLOY_SSH_KEY` and `SOPS_AGE_KEY`, variables `DROPLET_HOST` and `DROPLET_HOST_KEY`. It is shared with the web workflows, so those can read the same secrets.
- **Tag ruleset on `api-v*`:** restricts updates and deletions only. Creations are not restricted because the built-in Actions identity cannot be added to a ruleset bypass list, and restricting creation would block the workflow's own tag step.
- The required reviewer and the branch rule are enforced by GitHub, so a modified workflow file cannot skip them. The `main` check inside the workflow could be deleted by anyone who edits the file.

### 7. The agent side

- `CLAUDE.md` has the "Never" list: no `api-v*` tags, no `ssh` to the Droplet without explicit approval, no reading or printing secrets, never approve a run.
- The `deploy` skill covers web and backend with shared steps in `SKILL.md` and the details in `web.md` and `backend.md`.
- `.claude/settings.json`: `gh run *` and `gh workflow run deploy-backend.yml` allowed, `gh api`, `ssh`, `scp` ask, `api-v*` tag pushes and `sops -d` denied.
- Two approvals, in two places, protect different things: Claude's own prompts guard what the agent may run; the GitHub approval guards the Droplet and secrets and cannot be given by the agent.
- Known to-do: the wait-for-approval loop in `backend.md` is a compound shell command, so Claude prompts for it. Plan: move it into a script and allow exactly that script.

### 8. Things that went wrong while building it (worth remembering)

| What happened | Cause | Lesson |
|---|---|---|
| The first run did not stop for approval | The `prod` environment had no required reviewer | The gate is a GitHub setting, not workflow code |
| `jukebox-deploy: line 1: tmp: unbound variable` after a good deploy | `local tmp` in a function, but the `EXIT` trap ran after the function returned, with `set -u` on | Expand the variable when you set the trap: `trap "rm -rf '$tmp'" EXIT` |
| `malformed recipient "age1pq1..."` | Old sops did not know post-quantum age keys | Pin a recent tool version and test encrypt-only with the public keys |
| No GitHub Actions app in the ruleset bypass list | Built-in Actions identity is not an assignable actor | Restrict updates and deletions only |
| `sudo: a password is required` over `ssh host 'sudo ...'` | No terminal for the password prompt | `ssh -t` |
| Could not test with `ssh -i ~/deploy_ci_key` | The private key was deleted after loading into GitHub (secrets cannot be read back) | Test through the sudo rule, or make a new key |
| Claude prompted for the watch loop | Allow rules match command prefixes, not loops or `$(...)` | Put loops in a script and allow that script |
| First release failed its local health check on purpose | Test PR set `LISTEN_ADDR` to a wrong port | The deploy script rolled back to `good`; no tag was created |

### 9. Self-check questions

Answer these without looking. If you can't, that is the gap.

1. Why does the deploy job use an artifact instead of rebuilding?
2. Where exactly does the workflow pause for approval, and what is not available to the job while it waits?
3. Why does `good` move in `confirm` and not in `deploy`?
4. What are the three subcommands, and what happens if the client sends a fourth?
5. Why is the script root, and how does the `deploy` user reach it?
6. What does `ForceCommand` do, and why does `sudo` need `env_keep`?
7. Why can the app read env vars from a `root:root 600` file?
8. Who can decrypt a secret file, and who can write one?
9. Why is the tag created only after `confirm`?
10. Which protections are enforced by GitHub and which by repo files, and which of those can a workflow edit bypass?
11. Why do `current`/`env` and `good`/`good-env` move together?
12. What does a failed local check do, compared with a failed public check?
13. Why can't a release be moved or deleted once tagged, and why can the workflow still create one?
14. What does the rollback test (wrong port) prove, and what does it not prove?
