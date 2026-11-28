FROM node:22-alpine@sha256:1314fb30ec37592d5845e5a160d522c0e680972aa534549940b8d73bde88481a

RUN apk upgrade --no-cache \
    && apk add --no-cache \
    bash \
    git \
    curl \
    openssh-client \
    python3 \
    ripgrep \
    && npm install -g npm@11.21.3 \
    && npm install -g @anthropic-ai/claude-code@2.1.332 \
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
