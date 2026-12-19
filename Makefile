# Tip: Makefiles need real tab characters for indentation.
.PHONY: build build-linux run test vet check snapshot clean

# Stamp the version into the binary, the same way releases do.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
PKG     := github.com/ironsquishy/leviathan/internal/buildinfo
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan ./cmd/leviathan

# Cross-compile for a Linux server from any machine (no C compiler needed).
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan-linux-amd64 ./cmd/leviathan
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan-linux-arm64 ./cmd/leviathan

run:
	go run ./cmd/leviathan $(ARGS)

test:
	go test ./...

vet:
	go vet ./...

# Run before every commit.
check: vet test build

# Build a full release into dist/ without uploading anything.
snapshot:
	goreleaser release --snapshot --clean

clean:
	rm -rf bin dist