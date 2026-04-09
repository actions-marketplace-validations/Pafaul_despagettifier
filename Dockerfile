# syntax=docker/dockerfile:1
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION}-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends build-essential \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=1

RUN go build -trimpath -ldflags="-s -w" -o /out/despagettifier .

FROM debian:bookworm-slim

RUN groupadd --gid 65532 nonroot \
	&& useradd --uid 65532 --gid nonroot --shell /usr/sbin/nologin nonroot

COPY --from=builder --chmod=755 /out/despagettifier /despagettifier

COPY --chmod=755 scripts/action-entrypoint.sh /action-entrypoint.sh

USER 65532:65532

ENTRYPOINT ["/action-entrypoint.sh"]
