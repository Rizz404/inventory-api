# ---- Build stage ----
FROM docker.io/library/golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS modules

WORKDIR /app

ENV GOTOOLCHAIN=local \
  CGO_ENABLED=0 \
  GOOS=linux

COPY go.mod go.sum ./

# Modules and compiled dependencies stay in layers: CI runners keep the layer cache but not cache mounts.
RUN go mod download && go mod verify

# Lists the packages the application imports. The next stage is rebuilt only when this list or go.mod changes.
FROM modules AS imports

COPY . .

RUN go list -deps -f '{{if .Module}}{{if .Module.Main}}{{join .Imports "\n"}}{{end}}{{end}}' ./app ./cmd/seed \
  | grep -v "^$(go list -m)" | sort -u > /imports.txt \
  && test -s /imports.txt

FROM modules AS build

# goose v3.30.2 pins a vulnerable golang.org/x/net; drop the override once a goose release requires v0.64.0 or later.
RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache/go-build \
  mkdir /goose && cd /goose \
  && go mod init goose-build \
  && go get github.com/pressly/goose/v3/cmd/goose@v3.30.2 golang.org/x/net@v0.64.0 \
  && go build -o /out/goose github.com/pressly/goose/v3/cmd/goose

COPY --from=imports /imports.txt /imports.txt

# Same flags as the application builds below, otherwise the results are not reused.
RUN xargs go build -trimpath -tags netgo < /imports.txt

COPY . .

RUN go build -trimpath -tags netgo -ldflags="-s -w" -o /out/main ./app/main.go

RUN go build -trimpath -tags netgo -ldflags="-s -w" -o /out/seeder ./cmd/seed/main.go

# ---- Runtime stage ----
FROM docker.io/library/alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS runtime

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
