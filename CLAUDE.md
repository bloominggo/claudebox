# CLAUDE.md

## Project Overview

**claudebox** is a tool that runs Claude Code CLI inside a sandboxed Docker container. Claude can only access the project directory the user explicitly mounts.

## Architecture

- **Docker image**: Alpine Linux + Node 22 + Claude Code (npm global install), runs as non-root `claude` user
- **Two Docker Compose services** behind profiles:
  - `claudebox` (profile: `local`) — bind-mounts host `~/.claude` for auth
  - `claudebox-container` (profile: `container`) — uses a named Docker volume (`claude-config`) for auth
- **Entrypoint** (`docker/entrypoint.sh`): restores `.claude.json` from backup if missing, triggers `claude login` if no credentials found, then runs `claude`

## Key Components

| File | Purpose |
|---|---|
| `cli/claudebox` | Bash CLI entry point (Linux/macOS) |
| `cli/claudebox.cmd` | Batch CLI entry point (Windows) |
| `docker/Dockerfile` | Container image definition |
| `docker/docker-compose.yml` | Service definitions with `local` and `container` profiles |
| `docker/entrypoint.sh` | Auth bootstrap + Claude launcher |
| `install.sh` | Installer for Linux/macOS (adds to PATH via shell rc, builds image) |
| `install.cmd` | Installer for Windows (adds to user PATH via registry, builds image) |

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

- Installers (`install.sh` / `install.cmd`) add `cli/` to PATH and run `docker build`
- Image is tagged `claudebox`
- No external dependencies beyond Docker and a Claude account
