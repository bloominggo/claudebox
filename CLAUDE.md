# CLAUDE.md

## Project Overview

**claudebox** is a Go CLI tool that runs Claude Code inside a sandboxed Docker container. Claude can only access the project directory the user explicitly mounts.

## Architecture

- **Go CLI** (`cmd/claudebox/main.go`): single cross-platform binary built with Cobra, replaces the old bash/batch scripts
- **Docker image**: Alpine Linux + Node 22 + Claude Code (npm global install), runs as non-root `claude` user
- **Two Docker Compose services** behind profiles:
  - `claudebox` (profile: `local`) — bind-mounts host `~/.claude` for auth
  - `claudebox-container` (profile: `container`) — uses a named Docker volume (`claude-config`) for auth
- **Entrypoint** (`docker/entrypoint.sh`): restores `.claude.json` from backup if missing, triggers `claude login` if no credentials found, then runs `claude`

## Key Components

| File | Purpose |
|---|---|
| `cmd/claudebox/main.go` | Cobra CLI entry point, flag registration, orchestration |
| `internal/auth/prompt.go` | Auth mode resolution (flags or interactive prompt) |
| `internal/config/paths.go` | Cross-platform path resolution (compose file, config dir, project dir) |
| `internal/docker/compose.go` | Docker Compose command construction and execution with TTY passthrough |
| `docker/Dockerfile` | Container image definition |
| `docker/docker-compose.yml` | Service definitions with `local` and `container` profiles |
| `docker/entrypoint.sh` | Auth bootstrap + Claude launcher |
| `Makefile` | Build, cross-compile, install, test, clean targets |

## Auth Modes

`claudebox` supports two authentication modes (prompted interactively or via flags):

1. **`--local-auth`** — bind-mounts the host's `~/.claude` directory into the container. No login needed if the host already has credentials.
2. **`--container-auth`** — uses a named Docker volume. On first run, `entrypoint.sh` triggers `claude login`. Credentials persist across sessions in the volume.

## Commands

```bash
claudebox                        # interactive auth prompt
claudebox --local-auth           # reuse host ~/.claude
claudebox --container-auth       # login in container, persists via volume
claudebox [--flag] /path/to/dir  # mount a specific project directory
```

## Build & Install

```bash
make build          # compile for current platform → build/claudebox
make build-all      # cross-compile for linux/darwin/windows (amd64 + arm64)
make install        # go install to $GOPATH/bin
make test           # run all tests
make clean          # remove build artifacts
```

Requires Go 1.26+ and Docker. The only Go dependency is `github.com/spf13/cobra`.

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
