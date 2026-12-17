# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder

WORKDIR /src

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags "-s -w -X super-sub/internal/server/handler.Version=${VERSION}" \
    -o /out/super-sub ./cmd/super-sub

FROM alpine:3.21 AS runtime-base

LABEL org.opencontainers.image.source="https://github.com/du0wen/super-sub"
LABEL org.opencontainers.image.description="A unified proxy subscription manager and converter written in Go"
LABEL org.opencontainers.image.licenses="MIT"

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S supersub \
    && adduser -S -G supersub supersub \
    && mkdir -p /app /data \
    && chown -R supersub:supersub /app /data

WORKDIR /app

COPY web /app/web
COPY api/openapi.yaml /app/api/openapi.yaml
COPY configs/config.example.yaml /app/configs/config.example.yaml

USER supersub

EXPOSE 25500
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:25500/healthz || exit 1

ENTRYPOINT ["/app/super-sub"]
CMD ["-mode", "full", "-listen", "0.0.0.0", "-port", "25500", "-web-dir", "/app/web", "-db", "/data/super-sub.db"]

FROM runtime-base AS prebuilt

ARG TARGETOS
ARG TARGETARCH
COPY --chmod=0755 dist/bin/${TARGETOS}/${TARGETARCH}/super-sub /app/super-sub

FROM runtime-base AS final

COPY --from=builder --chmod=0755 /out/super-sub /app/super-sub
