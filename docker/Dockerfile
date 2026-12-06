FROM node:25-alpine@sha256:bdf2cca6fe3dabd014ea60163eca3f0f7015fbd5c7ee1b0e9ccb4ced6eb02ef4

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
