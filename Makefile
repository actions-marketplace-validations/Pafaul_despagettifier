BINARY ?= despagettifier
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
IMAGE ?= despagettifier

LDFLAGS ?= -s -w

.PHONY: all build test clean install docker-build

all: build

build:
	mkdir -p bin
	CGO_ENABLED=1 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(BINARY) .

test:
	go test ./...

clean:
	rm -rf bin/

install:
	CGO_ENABLED=1 go install -trimpath -ldflags="$(LDFLAGS)" .

docker-build:
	docker build \
		--build-arg GO_VERSION=$(shell sed -n 's/^go \([0-9.]*\).*/\1/p' go.mod) \
		-t $(IMAGE):$(VERSION) \
		.
