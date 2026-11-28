FROM node:26-alpine@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5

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
