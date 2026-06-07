# dev/Dockerfile.ua — local-dev build of the ua (upgrade-assistant) CLI.
#
# Two build modes:
#   1. Default (rebuild from source):  docker build -f dev/Dockerfile.ua -t ua:dev dev/
#   2. Use a pre-built binary:         docker build -f dev/Dockerfile.ua \
#                                         --build-arg DEV_BINARY=ua-linux-arm64 \
#                                         -t ua:dev dev/
#
# Both produce the same final image; the runtime stage is unchanged.
#
# Note: ua is a one-shot CLI tool (the Zadig upgrade-assistant). It runs as a
# Kubernetes Job, not a long-lived Deployment, so the runtime base is a plain
# alpine (no need for git, tzdata-asia, etc.).

# ---------- build stage ----------
FROM golang:1.24.1-alpine AS build

WORKDIR /app

ENV CGO_ENABLED=0 GOOS=linux
ENV GOCACHE=/gocache

COPY go.mod go.sum ./
RUN apk add --no-cache git && go mod download

COPY cmd cmd
COPY pkg pkg

ARG DEV_BINARY=""
RUN --mount=type=cache,id=gobuild,target=/gocache \
    if [ -n "$DEV_BINARY" ] && [ -f "./$DEV_BINARY" ]; then \
        cp "./$DEV_BINARY" /ua; \
    else \
        go build -v -o /ua ./cmd/ua; \
    fi

# ---------- runtime stage ----------
# ua is a CLI tool — plain alpine, no git/tzdata needed.
FROM alpine:3.18

# alpine mirror + ca-certificates (the Go runtime needs a CA bundle to talk
# to the K8s API and plutus-enterprise over TLS).
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /ua .

ENTRYPOINT ["/app/ua"]
