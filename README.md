<p align="center">
  <h1 align="center">📦 claudebox</h1>
  <p align="center">
    <em>Run Claude Code CLI in a sandboxed Docker container</em>
  </p>
  <p align="center">
    <a href="#-quick-start"><img src="https://img.shields.io/badge/get%20started-blue?style=for-the-badge" alt="Get Started"></a>
    <img src="https://img.shields.io/badge/platform-windows%20%7C%20linux-lightgrey?style=for-the-badge" alt="Platform">
    <img src="https://img.shields.io/badge/license-MIT-green?style=for-the-badge" alt="License">
    <img src="https://img.shields.io/badge/docker-required-blue?style=for-the-badge&logo=docker&logoColor=white" alt="Docker">
  </p>
</p>

---

## 🤔 What is this?

**claudebox** wraps [Claude Code](https://docs.anthropic.com/en/docs/claude-code) inside a minimal Docker container so that the AI assistant runs in an isolated sandbox. Claude can only access the project directory you explicitly mount, nothing else on your host.

### ✨ Features

- 🔒 **Sandboxed**, Claude can't touch your host filesystem beyond the mounted project
- 🔑 **Flexible auth**, reuse your local credentials or login inside the container; either way, auth persists across sessions
- 🖥️ **Cross-platform**, single binary for Windows and Linux
- ⚡ **One command**, just type `claudebox` from anywhere
- 🪶 **Lightweight**, built on Alpine Linux

---

## 📋 Prerequisites

- [Docker](https://docs.docker.com/get-docker/) installed and running
- A [Claude](https://claude.ai) account

---

## 🚀 Quick Start

### Option A: Download a release (recommended)

1. Go to the [Releases](https://github.com/bloominggo/claudebox/releases) page
2. Download the binary for your platform (e.g. `claudebox-linux-amd64` or `claudebox-windows-amd64.exe`)
3. Place it somewhere in your PATH
4. Run:

```bash
claudebox
```

The Docker image is pulled automatically on first run.

### Option B: Build from source

Requires [Go 1.26+](https://go.dev/dl/).

```bash
git clone https://github.com/bloominggo/claudebox.git
cd claudebox
make build
```

The binary is output to `build/`.

---

## 🛠️ Usage

```bash
# Launch Claude in the current directory (prompts for auth mode)
claudebox

# Launch with local auth (reuses ~/.claude from your host)
claudebox --local-auth

# Launch with container auth (login from scratch, persists via Docker volume)
claudebox --container-auth

# Launch in a specific project directory
claudebox /path/to/project
claudebox --local-auth /path/to/project

# Check version
claudebox --version
```

On first run, you'll be prompted to choose an authentication mode:

1. **Local auth**, bind-mounts your existing `~/.claude` config from the host into the container
2. **Container auth**, logs in from scratch inside the container, credentials are stored in a Docker volume and persist across sessions

Claude will only have access to the directory you mount; everything else on your host stays untouched.

---

## 📁 Project Structure

```
claudebox/
├── cmd/
│   └── claudebox/
│       └── main.go              # Cobra CLI entry point
├── internal/
│   ├── auth/
│   │   └── prompt.go            # Auth mode resolution and interactive prompt
│   ├── config/
│   │   └── paths.go             # Cross-platform path and config resolution
│   └── docker/
│       └── run.go               # Docker run execution with TTY passthrough
├── .claude/agents/          # Claude Code subagents (pipeline stages)
│   ├── implement.md             # Implementation agent prompt
│   ├── test.md                  # Test agent prompt
│   ├── review.md                # Review agent prompt
│   └── security.md              # Security audit agent prompt
├── docker/
│   ├── Dockerfile               # Alpine + Node + Claude Code
│   ├── docker-compose.yml       # (development only)
│   └── entrypoint.sh            # Auth bootstrap + Claude launcher
├── .github/
│   └── workflows/
│       └── ci.yml               # CI/CD: build, test, release, Docker Hub publish
├── go.mod
├── go.sum
├── Makefile
├── CLAUDE.md
├── LICENSE
└── README.md
```

---

## 🔧 How It Works

1. **`claudebox`** prompts for an auth mode (or accepts `--local-auth` / `--container-auth`), then runs `docker run` with:
   - The `bloominggo/claudebox` image from Docker Hub (pulled automatically if not cached)
   - Your project mounted at `/home/claude/workspace` (read/write)
   - **Local auth**, bind-mounts your host `~/.claude` directory into the container
   - **Container auth**, uses a named Docker volume (`claudebox-config`) so credentials persist across sessions
   - Interactive TTY for the CLI session
2. **`entrypoint.sh`** inside the container checks if auth exists; if not, runs `claude login` before starting

---

## 🤝 Contributing

### Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)

### Development workflow

```bash
# Clone and enter the repo
git clone https://github.com/bloominggo/claudebox.git
cd claudebox

# Build the CLI
make build

# Run tests
make test

# Build the Docker image locally for testing
docker build -t bloominggo/claudebox:latest docker/

# Test the binary
./build/claudebox --version
./build/claudebox
```

### Makefile targets

| Target | Description |
|---|---|
| `make build` | Compile for your current platform |
| `make build-all` | Cross-compile for Linux + Windows (amd64 + arm64) |
| `make install` | Install to `$GOPATH/bin` |
| `make test` | Run all unit tests |
| `make clean` | Remove build artifacts |

### CI/CD

A single GitHub Actions workflow (`.github/workflows/ci.yml`) handles everything:

- **Push to main** runs build + test on Linux
- **Pull requests** run build + test on Linux + Windows
- **Tag push (`v*`)** runs the full pipeline: build, test, cross-compile release binaries, create GitHub Release, and publish the Docker image to Docker Hub

### Releasing

```bash
git tag v0.1.0
git push origin v0.1.0
```

This automatically:
1. Runs tests
2. Cross-compiles 4 binaries (linux/windows x amd64/arm64)
3. Creates a GitHub Release with the binaries attached
4. Builds and pushes the Docker image as `bloominggo/claudebox:v0.1.0` and `bloominggo/claudebox:latest`

### Agent pipeline

The project uses Claude Code subagents in `.claude/agents/` for AI-assisted development:

```
implement → test → review → security
```

See [CLAUDE.md](CLAUDE.md) for details.

---

## 🗑️ Uninstall

Remove the `claudebox` binary from your PATH, then:

```bash
docker rmi bloominggo/claudebox
docker volume rm claudebox-config
```

---

## 📄 License

[MIT](LICENSE), use it freely, modify it, share it.
