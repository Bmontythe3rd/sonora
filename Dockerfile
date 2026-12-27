# Stage 1: Build Spotify-style React Web UI
FROM node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json ./
RUN npm install
COPY web/ ./
RUN npm run build

# Stage 2: Build single static Go binary with embedded Web UI
FROM golang:1.26-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/embed.go ./web/embed.go
COPY --from=web-builder /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/sonora ./cmd/sonora

# Stage 3: Minimal production runtime with FFmpeg
FROM alpine:3.21
RUN apk add --no-cache ffmpeg ca-certificates tzdata \
    && addgroup -S sonora && adduser -S -G sonora sonora \
    && mkdir -p /music /data && chown -R sonora:sonora /music /data

COPY --from=go-builder /out/sonora /usr/local/bin/sonora

USER sonora
ENV SONORA_HOST=0.0.0.0 \
    SONORA_PORT=4533 \
    SONORA_MUSIC_DIR=/music \
    SONORA_DATA_DIR=/data \
    SONORA_ENABLE_ENRICHMENT=true

EXPOSE 4533
VOLUME ["/music", "/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:4533/api/health || exit 1

ENTRYPOINT ["/usr/local/bin/sonora"]
