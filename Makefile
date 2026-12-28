# Tip: Makefiles need real tab characters for indentation.
.PHONY: build build-linux run dev up down logs user test vet fmt fmt-check ui-install ui-check ui check dist snapshot clean

# Stamp the version into the binary, the same way releases do.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
PKG     := github.com/ironsquishy/leviathan/internal/buildinfo
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

# The Docker dev environment (see compose.dev.yaml).
DEV_COMPOSE := docker compose -f compose.dev.yaml

# Go folders that gofmt looks at (ui/ is Prettier's job).
GO_DIRS := cmd internal web

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan ./cmd/leviathan

# Cross-compile for a Linux server from any machine (no C compiler needed).
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan-linux-amd64 ./cmd/leviathan
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/leviathan-linux-arm64 ./cmd/leviathan

run:
	go run ./cmd/leviathan $(ARGS)

# Go on :8080 and Vite on :5173 together. Open http://localhost:5173.
# Ctrl+C stops both.
dev:
	@trap 'kill 0' INT TERM; \
	go run ./cmd/leviathan serve --dev & \
	npm --prefix ui run dev & \
	wait

# Same as dev, but in Docker. Reloads on save; Ctrl+C stops it.
up:
	$(DEV_COMPOSE) up --watch

# Stop and remove the dev containers. Your data/ folder is kept.
down:
	$(DEV_COMPOSE) down

# Follow the dev containers' output from another terminal.
logs:
	$(DEV_COMPOSE) logs -f

# Make an account in the dev environment while it runs:
#   make user name=deckhand role=CREW     (role is optional)
user:
	$(DEV_COMPOSE) exec api go run ./cmd/leviathan user create $(name) $(if $(role),--role $(role))

test:
	go test ./...

vet:
	go vet ./...

# Format all Go and frontend code in place.
fmt:
	gofmt -w $(GO_DIRS)
	npm --prefix ui run format

# Fail if anything isn't formatted. Changes nothing.
fmt-check:
	@test -z "$$(gofmt -l $(GO_DIRS))" || { echo "Run make fmt. Not formatted:"; gofmt -l $(GO_DIRS); exit 1; }
	npm --prefix ui run format:check

# Install the frontend's packages exactly as the lock file says.
ui-install:
	npm --prefix ui ci

# Prettier, ESLint and TypeScript on the frontend.
ui-check:
	npm --prefix ui run check

# Build the dashboard into web/dist, where the Go binary embeds it from.
# Run before make build if you want the real UI in bin/leviathan.
ui:
	npm --prefix ui run build

# Run before every commit.
check: fmt-check vet test ui-check build

# The Linux release archives, with the dashboard inside, in dist/. Same
# names and layout as a GitHub release, so install.sh can use them:
#   scp dist/leviathan_linux_amd64.tar.gz dist/checksums.txt install.sh box:
ARCHES := amd64 arm64

dist: ui-install ui
	rm -rf dist
	@for arch in $(ARCHES); do \
		stage=dist/stage-$$arch; \
		echo "==> linux/$$arch"; \
		mkdir -p $$stage/packaging && \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o $$stage/leviathan ./cmd/leviathan && \
		cp README.md LICENSE.md $$stage/ && cp packaging/leviathan.service $$stage/packaging/ && \
		COPYFILE_DISABLE=1 tar --no-xattrs -czf dist/leviathan_linux_$$arch.tar.gz -C $$stage leviathan README.md LICENSE.md packaging && \
		rm -rf $$stage || exit 1; \
	done
	cd dist && shasum -a 256 leviathan_linux_*.tar.gz > checksums.txt
	@echo "==> dist/ is ready:" && ls -1 dist

# A full GoReleaser build into dist/ without uploading anything.
snapshot: ui-install ui
	goreleaser release --snapshot --clean

clean:
	rm -rf bin dist