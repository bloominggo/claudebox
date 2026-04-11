#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Add to shell rc file
if [ -f "$HOME/.zshrc" ]; then
    RC_FILE="$HOME/.zshrc"
elif [ -f "$HOME/.bashrc" ]; then
    RC_FILE="$HOME/.bashrc"
else
    RC_FILE="$HOME/.bashrc"
fi

# Check if already added
if grep -q "claudebox" "$RC_FILE" 2>/dev/null; then
    echo "claudebox is already in your PATH."
else
    echo "" >> "$RC_FILE"
    echo "# claudebox - sandboxed Claude Code CLI" >> "$RC_FILE"
    echo "export PATH=\"\$PATH:$SCRIPT_DIR/cli\"" >> "$RC_FILE"
    echo "Added claudebox to PATH in $RC_FILE"
fi

# Check for existing Claude config
if [ -d "$HOME/.claude" ]; then
    echo "Found existing ~/.claude config — claudebox will use your local auth."
else
    echo "No ~/.claude found — Claude will ask you to login on first run."
fi

# Build the Docker image
echo ""
echo "Building claudebox Docker image..."
docker build -t claudebox "$SCRIPT_DIR/docker"

echo ""
echo "Done! Restart your terminal, then run: claudebox"
