<p align="center">
  <h1 align="center">📦 claudebox</h1>
  <p align="center">
    <em>Run Claude Code CLI in a sandboxed Docker container</em>
  </p>
  <p align="center">
    <a href="#-quick-start"><img src="https://img.shields.io/badge/get%20started-blue?style=for-the-badge" alt="Get Started"></a>
    <img src="https://img.shields.io/badge/platform-windows%20%7C%20linux%20%7C%20macos-lightgrey?style=for-the-badge" alt="Platform">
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
- 🖥️ **Cross-platform**, works on Windows, Linux, and macOS
- ⚡ **One command**, just type `claudebox` from anywhere
- 🪶 **Lightweight**, built on Alpine Linux

---

## 📋 Prerequisites

- [Docker](https://docs.docker.com/get-docker/) installed and running
- A [Claude](https://claude.ai) account

---

## 🚀 Quick Start

### 1. Clone the repo

```bash
git clone https://github.com/your-username/claudebox.git
cd claudebox
```

### 2. Install

**Windows:**
```cmd
install.cmd
```

**Linux / macOS:**
```bash
chmod +x install.sh
./install.sh
```

This adds `claudebox` to your PATH and builds the Docker image.

### 3. Restart your terminal

### 4. Run

```bash
claudebox
```

You'll be prompted to choose an authentication mode:

1. **Local auth**, mounts your existing `~/.claude` config from the host into the container
2. **Container auth**, logs in from scratch inside the container, credentials are stored in a Docker volume and persist across sessions

You can also skip the prompt by passing a flag directly:

```bash
claudebox --local-auth          # reuse host credentials
claudebox --container-auth      # login inside the container
```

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
```

Claude will only have access to the directory you mount; everything else on your host stays untouched.

---

## 📁 Project Structure

```
claudebox/
├── cli/
│   ├── claudebox        # CLI entry point (Linux/macOS)
│   └── claudebox.cmd    # CLI entry point (Windows)
├── docker/
│   ├── Dockerfile         # Alpine + Node + Claude Code
│   ├── docker-compose.yml # Service definition
│   └── entrypoint.sh      # Auto-login on first run
├── install.sh             # Installer (Linux/macOS)
├── install.cmd            # Installer (Windows)
├── LICENSE
└── README.md
```

---

## 🔧 How It Works

1. **`install`**, builds the Docker image and adds `cli/` to your system PATH
2. **`claudebox`**, prompts for an auth mode (or accepts `--local-auth` / `--container-auth`), then runs `docker compose run` with:
   - Your project mounted at `/home/claude/workspace` (read/write)
   - **Local auth**, bind-mounts your host `~/.claude` directory into the container
   - **Container auth**, uses a named Docker volume for `~/.claude` so credentials persist across sessions
   - Interactive TTY for the CLI session
3. **`entrypoint.sh`**, checks if auth exists; if not, runs `claude login` before starting

---

## 🗑️ Uninstall

Remove the PATH entry from your shell config (`~/.bashrc`, `~/.zshrc`) or Windows user PATH, then:

```bash
docker rmi claudebox
docker volume rm claudebox_claude-config
```

---

## 📄 License

[MIT](LICENSE), use it freely, modify it, share it.
