# syntax=docker/dockerfile:1

# ---- build: compiles both binaries (static, no cgo) ----
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fakeprovider ./cmd/fakeprovider

# ---- fakeprovider: placeholder Bible API for demos (docker compose --profile fake) ----
FROM alpine:3 AS fakeprovider
COPY --from=build /out/fakeprovider /usr/local/bin/fakeprovider
USER 10001
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/fakeprovider"]

# ---- api: default target (last stage) ----
FROM alpine:3 AS api
RUN adduser -D -u 10001 app \
 && mkdir -p /data \
 && chown app:app /data
COPY --from=build /out/api /usr/local/bin/api
ENV PORT=8080 \
    GIN_MODE=release \
    FAVORITES_FILE=/data/favorites.json
# Named volumes are initialised with this directory's ownership, so the
# non-root user can write the favorites file.
VOLUME ["/data"]
EXPOSE 8080
USER app
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1
ENTRYPOINT ["/usr/local/bin/api"]
