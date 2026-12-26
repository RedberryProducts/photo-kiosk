FROM node:24-slim AS node
FROM golang:1.27-bookworm
WORKDIR /app

# Install development tools only. Compose mounts each application's source.
RUN apt-get update && apt-get install -y --no-install-recommends xz-utils && rm -rf /var/lib/apt/lists/*
RUN set -eu; \
    arch="$(uname -m)"; \
    case "$arch" in \
        aarch64) checksum=9702339a0ba6d5548e7a4b19db1e29a75d27da703932ba3359dc85dcbc9cf6aa ;; \
        x86_64) checksum=d0c3a526a409e2e078c12a26f1d8df258bd4a59d35dba0bd09b63119b80d1e60 ;; \
        *) exit 1 ;; \
    esac; \
    curl -fsSL --retry 3 "https://github.com/laravel/cli-releases/releases/download/v0.5.5/laravel-cli-$arch-unknown-linux-gnu.tar.xz" -o /tmp/cli.tar.xz; \
    echo "$checksum  /tmp/cli.tar.xz" | sha256sum -c -; \
    tar -xJf /tmp/cli.tar.xz -C /usr/local/bin --strip-components=1 "laravel-cli-$arch-unknown-linux-gnu/laravel"; \
    rm /tmp/cli.tar.xz
RUN go install github.com/air-verse/air@v1.67.4

COPY --from=node /usr/local/ /usr/local/
ENV APP_ENV=local SERVER_HOST=0.0.0.0 SERVER_PORT=8000
CMD set -e; \
    if ! sha256sum -c node_modules/.docker-deps >/dev/null 2>&1; then \
        npm ci --prefer-offline --no-audit --no-fund; \
        sha256sum package.json package-lock.json > node_modules/.docker-deps; \
    fi; \
    exec laravel dev
