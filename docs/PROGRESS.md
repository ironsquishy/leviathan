# Leviathan progress

A self-hosted game server dashboard: a Go daemon with an embedded React UI,
SQLite, Docker-managed game servers, permissions, 2FA and a one-line Linux
install. Built step by step as a hands-on way to learn Go.

Last updated: 2026-12-10

## Goals

- Easy-to-use dashboard for hosting game servers to play with friends.

- Permission structure (RBAC) that controls what each user can do.

- Reachable over the public internet like any other website.

- Secure login, with 2FA.

- Installable on another Linux machine with minimal setup, like an app.

## Roadmap

| Step | What | Status | Commit |
| ---- | ---- | ------ | ------ |
| 1 | `leviathan version` CLI (cobra) | Done | `eb87e53` |
| 2 | `serve`: HTTP server, `/api/health`, embedded UI, graceful shutdown | Done | `a129d1c` |
| 3 | Config (TOML + env) and SQLite store with migrations | Done | `4b5136c`, `7c6be5d` |
| 4 | GraphQL API with gqlgen at `/graphql` | In progress | |
| 5 | Login and sessions | Not started | |
| 6 | Docker: list and start game servers | Not started | |
| 7 | Live console (GraphQL subscriptions + raw WebSocket for logs) | Not started | |
| 8 | RBAC (`@hasPermission` directive + service checks) | Not started | |
| 9 | Cross-compiling and the installer (goreleaser) | Not started | |

## Decisions

- **Module path:** `github.com/ironsquishy/leviathan`, Go 1.27.

- **CLI:** cobra. Commands are built by constructors (`newRootCmd()`), not package-level vars, so tests stay isolated.

- **SQLite driver:** `modernc.org/sqlite` (pure Go, no cgo) so cross-compiling for Linux stays easy.

- **Config:** defaults, then optional TOML file, then `LEVIATHAN_*` env vars. Fixed names are private constants; derived paths are methods on `Config` (`DBPath()`, `EnsureDataDir()`).

- **API:** GraphQL with gqlgen for the UI. `/api/health` and static files stay plain `net/http`. Resolvers are thin; logic lives in `internal/service`.

- **Production GraphQL:** introspection and playground only with `serve --dev`; query complexity is capped.

- **Console logs:** raw WebSocket (high volume); status and metrics via GraphQL subscriptions.

## Go concepts covered so far

- Modules, packages, `internal/`, exported vs unexported names.

- Errors as values, `%w` wrapping, `errors.Is` / `errors.As`, sentinel errors, `errors.Join`.

- Structs, methods, value vs pointer receivers, struct tags.

- Small consumer-side interfaces (`pinger`, `userStore`, `userLister`) and fakes in tests.

- `net/http` handlers and `ServeMux` method patterns, `httptest`.

- `embed`, goroutines, channels, `select`, `context`, graceful shutdown.

- `database/sql`, transactions, embedded migrations.

- Table-driven tests with `t.Run`, `t.TempDir`, `t.Setenv`.

- Code generation with `go generate` and `go tool` (step 4).

## Next up

Type in the step 4 reference code (gqlgen), run `go generate ./...`, then
`make check` and `go run ./cmd/leviathan serve --dev` to try the playground.
