#!/bin/bash
set -e

# Restore .claude.json from backup if missing
if [ ! -f "$HOME/.claude.json" ]; then
    BACKUP=$(ls -t "$HOME/.claude/backups/.claude.json.backup."* 2>/dev/null | head -1)
    if [ -n "$BACKUP" ]; then
        cp "$BACKUP" "$HOME/.claude.json"
    fi
fi

# If no auth config exists yet, run login first
if [ ! -f "$HOME/.claude/.credentials.json" ]; then
    echo "No Claude auth found. Starting login..."
    claude login
fi

exec claude "$@"
