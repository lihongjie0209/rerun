BINARY_NAME=rerun
GO=go
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commit=$(shell git rev-parse --short HEAD 2>/dev/null || echo none)"

.PHONY: all build clean test test-e2e lint fmt

all: test build

build:
	$(GO) build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/rerun

clean:
	rm -rf bin/ coverage.out coverage.html

test:
	$(GO) test -race -coverprofile=coverage.out ./...

test-e2e:
	$(GO) test -tags=e2e -count=1 -timeout=120s ./internal/cli/

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
