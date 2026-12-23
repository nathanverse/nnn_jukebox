# Why build both `go build ./...` and the deploy target in CI

- [ ] Learned

## Context

Where this shows up in the project: `.github/workflows/ci-backend.yml` runs on every PR that touches the backend, and has two build steps:

```yaml
- name: Build
  run: go build ./...

- name: Build linux/amd64 (same target as deploy)
  env:
    GOOS: linux
    GOARCH: amd64
    CGO_ENABLED: '0'
  run: go build -ldflags "-X main.version=ci" -o /dev/null ./cmd/stub
```

The second step is the same command `deploy-backend.yml` uses to build the binary that goes to the Droplet, so a build problem shows up on the PR instead of at deploy time. Today the stub is the only program, so the two steps overlap a lot.

## Description

Both steps compile the backend and throw the result away. They answer different questions:

| | `go build ./...` | build for the deploy target |
|---|---|---|
| Packages | every package under `backend/` | only `./cmd/stub`, the program that ships |
| Target | the runner's own OS and CPU | `GOOS=linux GOARCH=amd64`, the Droplet's target |
| cgo | default (on) | `CGO_ENABLED=0`: a static binary, no C libraries |
| Flags | none | `-ldflags "-X main.version=ci"`, as in the deploy build |

What each one catches:

- `go build ./...` finds compile errors in any package, including libraries that no program imports yet. Building only `cmd/stub` would never see those.
- The deploy-target build finds problems that only appear in the shipped binary: code that needs cgo, a platform-specific file that breaks on linux/amd64, or a bad `-ldflags`.

Terms:

- `GOOS` / `GOARCH`: the target operating system and CPU for the build.
- `CGO_ENABLED=0`: disable cgo, so the binary does not depend on C libraries on the server.
- `-ldflags "-X main.version=..."`: set a string variable at link time. This is how the release tag ends up in `/version`.
- `./...`: Go's pattern for "this directory and every package below it".
