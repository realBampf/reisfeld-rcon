FROM golang:1.25 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=0.11.3-suite
ARG GIT_COMMIT=unknown
ARG BUILD_DATE=unknown
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go test -timeout 90s ./api ./internal/... ./rcon ./seeding ./cmd/...
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && for target in hllrcon seeding-monitor chat-monitor squad-monitor welcome-monitor vip-worker reisfeld rewardsctl; do \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-X main.Version=${VERSION} -X main.GitCommit=${GIT_COMMIT} -X main.BuildDate=${BUILD_DATE}" -o /out/$target ./cmd/$target || exit 1; done

FROM alpine:3.22 AS runtime
ARG VERSION=0.11.3-suite
ARG GIT_COMMIT=unknown
ARG BUILD_DATE=unknown
LABEL org.opencontainers.image.version=$VERSION org.opencontainers.image.revision=$GIT_COMMIT org.opencontainers.image.created=$BUILD_DATE
RUN apk add --no-cache ca-certificates tzdata tini && \
    addgroup -g 10001 -S reisfeld && adduser -u 10001 -S -G reisfeld reisfeld
WORKDIR /app
COPY LICENSE THIRD_PARTY_NOTICES.md /app/
COPY --from=builder /out /app/bin
COPY frontend /app/frontend
COPY deploy/defaults /app/defaults
ENV REISFELD_BINARY_DIR=/app/bin REISFELD_DATA_DIR=/data REISFELD_DEFAULTS_DIR=/app/defaults \
    REISFELD_MODULE_CONFIG_DIR=/data/runtime MONITOR_STATUS_DIR=/data/status/modules \
    VIP_REWARD_ENGINE=sqlite VIP_REWARD_DB=/data/rewards/rewards.sqlite VIP_REWARD_DIR=/data/rewards \
    VIP_PROTECTION_PATH=/data/rewards/permanent-vips.json VIP_REWARD_ENABLE=false VIP_REWARD_EXPIRE=false \
    SEEDING_STATUS_PATH=/data/status/seeding.json SEEDING_CONFIG_PATH=/data/seeding.json \
    CHAT_CONFIG_PATH=/data/chat/chat-config.json MONITOR_CONFIG_DIR=/data/monitors \
    DRY_RUN=true ENABLE_PUNISH=false WELCOME_DRY_RUN=true SQUAD_DRY_RUN=true CHAT_DRY_RUN=true
RUN mkdir -p /data && chown -R 10001:10001 /data
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=3 CMD ["/app/bin/reisfeld", "--health"]
ENTRYPOINT ["/sbin/tini", "--", "/app/bin/reisfeld"]

FROM builder AS demo-builder
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /out/dev-rcon ./cmd/dev-rcon

FROM runtime AS demo
COPY --from=demo-builder /out/dev-rcon /app/bin/dev-rcon
ENV RCON_HOST=127.0.0.1 RCON_PORT=17789 RCON_PASSWORD=local-demo VIP_REWARD_ENABLE=true
ENTRYPOINT ["/sbin/tini", "--", "/bin/sh", "-c", "/app/bin/dev-rcon & exec /app/bin/reisfeld"]

# A plain docker build must produce the production suite, never the demo.
FROM runtime AS release
