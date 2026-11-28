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

The pipeline stages are Claude Code subagents in `.claude/agents/`. Each one defines the role, scope, checklist and expected output for its stage.

| Agent | File | Purpose |
|---|---|---|
| Implementer | `.claude/agents/implement.md` | Writes Go source code following Cobra patterns and Go idioms |
| Tester | `.claude/agents/test.md` | Writes unit tests using stdlib `testing`, table-driven where appropriate |
| Reviewer | `.claude/agents/review.md` | Reviews code quality, error handling, Go conventions, coverage gaps |
| Security | `.claude/agents/security.md` | Audits Go code, Docker config, CI workflows and dependencies; gives a pass/fail verdict |

### Pipeline (mandatory)

Before making ANY change to the repo (Go code, `docker/` files, CI workflows, Dependabot config, `Makefile`, `go.mod`), follow this pipeline. Each stage's output feeds into the next:

```
implement → test → review → security
```

1. **Implementer** writes all Go code, verifies it compiles
2. **Tester** writes tests for the implemented code, verifies they pass
3. **Reviewer** reviews both source and test code, produces findings to fix
4. **Security** audits the full codebase, Docker and CI config, produces a pass/fail verdict

Rules:
- Run each stage with its subagent from `.claude/agents/`, in order.
- If a stage doesn't apply to the change (for example, no Go code changed), say which stage is skipped and why.
- Never skip the **Security** stage for changes to Go code, `docker/` or `.github/`.
- Don't call a change finished until Security returns **pass**.
