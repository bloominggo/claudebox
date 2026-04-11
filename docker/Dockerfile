FROM node:22-alpine

RUN apk add --no-cache \
    bash \
    git \
    curl \
    openssh-client \
    python3 \
    ripgrep \
    && npm install -g @anthropic-ai/claude-code \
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
