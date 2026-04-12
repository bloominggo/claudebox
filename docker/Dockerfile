FROM node:22-alpine@sha256:4d64b49e6c891c8fc821007cb1cdc6c0db7773110ac2c34bf2e6960adef62ed3

RUN apk upgrade --no-cache \
    && apk add --no-cache \
    bash \
    git \
    curl \
    openssh-client \
    python3 \
    ripgrep \
    && npm install -g @anthropic-ai/claude-code@2.1.104 \
    && rm -rf /root/.npm /tmp/*

COPY --chmod=755 entrypoint.sh /usr/local/bin/entrypoint.sh

RUN adduser -D -s /bin/bash claude \
    && mkdir -p /home/claude/.claude \
    && chown claude:claude /home/claude/.claude
USER claude
WORKDIR /home/claude/workspace

LABEL app="claudebox" \
      description="Sandboxed Claude Code CLI"

ENTRYPOINT ["entrypoint.sh"]
