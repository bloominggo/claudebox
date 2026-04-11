# CLAUDE.md

## Project Overview

**claudebox** is a Go CLI tool that runs Claude Code inside a sandboxed Docker container. The CLI pulls the `bloominggo/claudebox` image from Docker Hub and runs it with the user's project directory mounted. Users download a single binary and run it; no cloning or building required.

## Architecture

- **Go CLI** (`cmd/claudebox/main.go`): single cross-platform binary built with Cobra, runs `docker run` directly against the Docker Hub image
- **Docker image** (`bloominggo/claudebox`): Alpine Linux + Node 22 + Claude Code, runs as non-root `claude` user, published to Docker Hub on each release
- **Entrypoint** (`docker/entrypoint.sh`): restores `.claude.json` from backup if missing, triggers `claude login` if no credentials found, then runs `claude`
- **CI/CD** (`.github/workflows/ci.yml`): single workflow with build → test → release stages, publishes both Go binaries and Docker image on tag push

## Key Components

| File | Purpose |
|---|---|
| `cmd/claudebox/main.go` | Cobra CLI entry point, flag registration, orchestration |
| `internal/auth/prompt.go` | Auth mode resolution (flags or interactive prompt) |
| `internal/config/paths.go` | Cross-platform path resolution (config dir, project dir) |
| `internal/docker/run.go` | Docker run command construction and execution with TTY passthrough |
| `docker/Dockerfile` | Container image definition |
| `docker/entrypoint.sh` | Auth bootstrap + Claude launcher |
| `.github/workflows/ci.yml` | CI/CD pipeline (build, test, release, Docker Hub publish) |
| `Makefile` | Build, cross-compile, install, test, clean targets |

## Auth Modes

`claudebox` supports two authentication modes (prompted interactively or via flags):

1. **`--local-auth`** — bind-mounts the host's `~/.claude` directory into the container. No login needed if the host already has credentials.
2. **`--container-auth`** — uses a named Docker volume (`claudebox-config`). On first run, `entrypoint.sh` triggers `claude login`. Credentials persist across sessions in the volume.

## Commands

```bash
claudebox                        # interactive auth prompt
claudebox --local-auth           # reuse host ~/.claude
claudebox --container-auth       # login in container, persists via volume
claudebox [--flag] /path/to/dir  # mount a specific project directory
claudebox --version              # show version
```

## Build & Install

```bash
make build          # compile for current platform → build/claudebox
make build-all      # cross-compile for linux/windows (amd64 + arm64)
make install        # go install to $GOPATH/bin
make test           # run all tests
make clean          # remove build artifacts
```

Requires Go 1.26+ and Docker. The only Go dependency is `github.com/spf13/cobra`.

Version is injected at build time: `make build VERSION=v1.0.0`

## Releasing

```bash
git tag v1.0.0
git push origin v1.0.0
```

The CI workflow automatically builds binaries, creates a GitHub Release, and publishes the Docker image to Docker Hub.

## Agents

Agent prompt files live in `agents/`. They define the role, scope, and expected output for each stage of the development pipeline.

| Agent | File | Purpose |
|---|---|---|
| Implementer | `agents/implement.md` | Writes Go source code following Cobra patterns and Go idioms |
| Tester | `agents/test.md` | Writes unit tests using stdlib `testing`, table-driven where appropriate |
| Reviewer | `agents/review.md` | Reviews code quality, error handling, Go conventions, coverage gaps |
| Security | `agents/security.md` | Audits for command injection, path traversal, dependency vulns, Docker risks |

### Pipeline

Execute agents in this order. Each agent's output feeds into the next:

```
implement → test → review → security
```

1. **Implementer** writes all Go code, verifies it compiles
2. **Tester** writes tests for the implemented code, verifies they pass
3. **Reviewer** reviews both source and test code, produces findings to fix
4. **Security** audits the full codebase and Docker config, produces a pass/fail verdict
