# ---- Frontend build stage ----
FROM docker.io/library/node:26-alpine@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5 AS frontend-build

WORKDIR /src/frontend

COPY frontend/package.json frontend/package-lock.json ./

RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY frontend/ ./

RUN npm run build

# ---- Backend build stage ----
FROM docker.io/library/golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS backend-build

WORKDIR /src/backend

COPY backend/go.mod backend/go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download -x && go mod verify

COPY backend/ ./

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/server ./cmd/server

# ---- Runtime stage ----
FROM docker.io/library/alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc AS runtime

WORKDIR /app

RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 app \
    && adduser -D -H -u 10001 -G app app \
    && mkdir -p /app/data \
    && chown app:app /app/data

COPY --from=backend-build /out/server /app/server
COPY --from=frontend-build /src/frontend/dist /app/web

RUN chmod 0555 /app/server

ENV PORT=8080 \
    GIN_MODE=release \
    STATIC_DIR=/app/web \
    DB_DRIVER=sqlite \
    DB_DSN=/app/data/db.sqlite

USER 10001:10001

RUN test "$(id -u)" = "10001" \
    && test "$(id -g)" = "10001" \
    && test -x /app/server \
    && test ! -w /app/server \
    && test -r /app/web/index.html \
    && test -w /app/data

EXPOSE 8080

VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
    CMD if [ "$DB_DRIVER" = "sqlite" ] && [ "$DB_DSN" = "/app/data/db.sqlite" ]; then \
    test -w /app/data && test -x /app/data && test -r /app/data/db.sqlite && test -w /app/data/db.sqlite || exit 1; \
    fi; \
    wget -q -T 3 -O /dev/null "http://127.0.0.1:${PORT}/api/health" || exit 1

ENTRYPOINT ["/app/server"]
