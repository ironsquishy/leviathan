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
| 4 | GraphQL API with gqlgen at `/graphql` | Done | `67610a1` |
| 5 | Login and sessions | In progress | |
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

- **Auth:** Argon2id (OWASP params) via `golang.org/x/crypto`; random 32-byte session tokens in an HttpOnly, Secure, SameSite=Lax cookie; only the SHA-256 of a token is stored; sessions last 7 days; login is JSON-only to block CSRF form posts; login checks live in the service layer.

- **Package layout:** one folder per package; split a package by topic into files (`users.go`, `sessions.go`), not subfolders. Subfolders are for separate pieces with their own API (`internal/auth`, later `internal/docker`).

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

- Code generation with `go generate` and `go tool`, layered packages (graph, service, store).

## Next up

Refactor (before step 5): `internal/store` is split by topic. `store.go`
keeps Open, Close and PingContext; the user queries moved to `users.go`.
Done in the working tree, ready to commit.

Step 5: login and sessions. Type in the reference code from the code page:
Argon2id password hashes, `POST /api/login` and `/api/logout`, session
cookies backed by a `sessions` table, session middleware, a `me` query,
`users` behind login, and `leviathan user create <name>`.

Known gaps for later: login rate limiting and 2FA.
