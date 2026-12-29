# ---- Build stage ----
# Keep the Go version equal to go-version in .github/workflows/ci.yaml, which compiles the released binaries.
FROM docker.io/library/golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build

WORKDIR /app

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
  go mod download && go mod verify

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  CGO_ENABLED=0 GOOS=linux go build -trimpath -tags netgo -ldflags="-s -w" -o /out/main ./app/main.go

RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  CGO_ENABLED=0 GOOS=linux go build -trimpath -tags netgo -ldflags="-s -w" -o /out/seeder ./cmd/seed/main.go

# CI may replace this stage with binaries compiled on the runner.
FROM scratch AS binaries
COPY --from=build /out/main /out/seeder /

FROM docker.io/library/golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS goose

ENV GOTOOLCHAIN=local

# goose v3.30.2 pins a vulnerable golang.org/x/net; drop the override once a goose release requires v0.64.0 or later.
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  mkdir /goose && cd /goose \
  && go mod init goose-build \
  && go get github.com/pressly/goose/v3/cmd/goose@v3.30.2 golang.org/x/net@v0.64.0 \
  && go build -o /out/goose github.com/pressly/goose/v3/cmd/goose

# ---- Runtime stage ----
FROM docker.io/library/alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS runtime

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata curl \
  && addgroup -S app \
  && adduser -S -D -h /home/app -G app app \
  && mkdir -p /home/app \
  && chown app:app /home/app

COPY --from=goose /out/goose /usr/local/bin/goose
COPY --from=binaries /main /app/main
COPY --from=binaries /seeder /app/seeder
COPY db/migrations /app/db/migrations
COPY assets /app/assets

# Runs after the app files so application changes also refresh a stale cached upgrade.
RUN apk upgrade --no-cache

RUN chmod 0555 /app/main /app/seeder /usr/local/bin/goose \
  && chmod -R a+rX,go-w /app/db/migrations /app/assets

ENV TZ=Asia/Jakarta \
  HOME=/home/app \
  ADDR=:5000

USER app:app

RUN test "$(id -u)" != "0" \
  && test "$(id -g)" != "0" \
  && test -x /app/main \
  && test -x /app/seeder \
  && test -x /usr/local/bin/goose \
  && test ! -w /app/main \
  && test ! -w /app/seeder \
  && test -r /app/db/migrations \
  && test -r /app/assets \
  && test -w "$HOME"

EXPOSE 5000

HEALTHCHECK --interval=30s --timeout=5s --start-period=40s --retries=3 \
  CMD curl -fsS http://127.0.0.1:5000/livez || exit 1

# Platform CD only restarts this service, so pending goose migrations must run on start.
CMD ["sh", "-ec", "goose -dir /app/db/migrations postgres \"$DSN\" up && exec /app/main"]
