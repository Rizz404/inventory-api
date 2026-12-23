# ---- Build stage ----
FROM docker.io/library/golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build

WORKDIR /app

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
  go mod download && go mod verify

# goose v3.30.2 pins a vulnerable golang.org/x/net; drop the override once a goose release requires v0.64.0 or later.
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  mkdir /goose && cd /goose \
  && go mod init goose-build \
  && go get github.com/pressly/goose/v3/cmd/goose@v3.30.2 golang.org/x/net@v0.64.0 \
  && go build -o /out/goose github.com/pressly/goose/v3/cmd/goose

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  CGO_ENABLED=0 GOOS=linux go build -trimpath -tags netgo -ldflags="-s -w" -o /out/main ./app/main.go

RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  CGO_ENABLED=0 GOOS=linux go build -trimpath -tags netgo -ldflags="-s -w" -o /out/seeder ./cmd/seed/main.go

# ---- Runtime stage ----
FROM docker.io/library/alpine:3.24@sha256:0f49f331d9212aff11b932863be4eb01cdf962969aa86dab7d1ee21ac6f5f52b AS runtime

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata curl \
  && addgroup -S app \
  && adduser -S -D -h /home/app -G app app \
  && mkdir -p /home/app \
  && chown app:app /home/app

COPY --from=build /out/goose /usr/local/bin/goose
COPY --from=build /out/main /app/main
COPY --from=build /out/seeder /app/seeder
COPY --from=build /app/db/migrations /app/db/migrations
COPY --from=build /app/assets /app/assets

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
