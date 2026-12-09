# Step 3: config and SQLite (reference code)

Verified on 2026-12-09: `gofmt`, `go vet` and `go test ./...` all clean. Type it in file by file, in the order below.

Dependencies:

```bash
go get github.com/BurntSushi/toml@latest modernc.org/sqlite@latest && go mod tidy
```

## `internal/config/config.go`

```go
// Package config loads Leviathan's settings from defaults, an optional
// TOML file, and environment variables, in that order.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config holds every setting the daemon needs at startup.
type Config struct {
	Addr    string `toml:"addr"`
	DataDir string `toml:"data_dir"`
}

// Default returns the settings used when nothing else is configured.
func Default() Config {
	return Config{
		Addr:    ":8080",
		DataDir: "./data",
	}
}

// Load builds a Config. An empty path or a missing file is not an error;
// a file that exists but cannot be parsed is.
func Load(path string) (Config, error) {
	cfg := Default()

	if path != "" {
		if err := loadFile(path, &cfg); err != nil {
			return Config{}, fmt.Errorf("load config %s: %w", path, err)
		}
	}

	applyEnv(&cfg)

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func loadFile(path string, cfg *Config) error {
	md, err := toml.DecodeFile(path, cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return fmt.Errorf("unknown keys: %v", undecoded)
	}
	return nil
}

func applyEnv(cfg *Config) {
	if v, ok := os.LookupEnv("LEVIATHAN_ADDR"); ok {
		cfg.Addr = v
	}
	if v, ok := os.LookupEnv("LEVIATHAN_DATA_DIR"); ok {
		cfg.DataDir = v
	}
}

func (c Config) validate() error {
	var errs []error
	if strings.TrimSpace(c.Addr) == "" {
		errs = append(errs, errors.New("addr must not be empty"))
	}
	if strings.TrimSpace(c.DataDir) == "" {
		errs = append(errs, errors.New("data_dir must not be empty"))
	}
	return errors.Join(errs...)
}
```

## `internal/config/config_test.go`

```go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		file    string            // TOML contents; "" means no file
		env     map[string]string // env vars to set for this case
		want    Config
		wantErr bool
	}{
		{
			name: "defaults when no file",
			want: Default(),
		},
		{
			name: "file overrides defaults",
			file: "addr = \":9000\"\ndata_dir = \"/var/lib/leviathan\"\n",
			want: Config{Addr: ":9000", DataDir: "/var/lib/leviathan"},
		},
		{
			name: "env overrides file",
			file: "addr = \":9000\"\n",
			env:  map[string]string{"LEVIATHAN_ADDR": ":7000"},
			want: Config{Addr: ":7000", DataDir: "./data"},
		},
		{
			name:    "unknown key is rejected",
			file:    "adr = \":9000\"\n",
			wantErr: true,
		},
		{
			name:    "malformed toml is rejected",
			file:    "addr = \n",
			wantErr: true,
		},
		{
			name:    "empty addr fails validation",
			env:     map[string]string{"LEVIATHAN_ADDR": ""},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v) // restored automatically after the subtest
			}

			path := filepath.Join(t.TempDir(), "leviathan.toml")
			if tc.file != "" {
				if err := os.WriteFile(path, []byte(tc.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			got, err := Load(path)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got config %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
```

## `internal/store/migrations/0001_users.sql`

```sql
CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    username      TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
```

## `internal/store/store.go`

```go
// Package store owns Leviathan's SQLite database: opening it, migrating
// the schema, and the queries the rest of the app uses.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrUsernameTaken is returned by CreateUser when the username exists.
var ErrUsernameTaken = errors.New("username already taken")

// Store wraps the database connection pool.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path and applies
// any pending migrations.
func Open(ctx context.Context, path string) (*Store, error) {
	// _pragma params run on every new connection in the pool.
	dsn := "file:" + path +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// sql.Open is lazy; Ping makes it actually connect.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect db: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate db: %w", err)
	}
	return s, nil
}

// Close releases the connection pool.
func (s *Store) Close() error {
	return s.db.Close()
}

// PingContext reports whether the database is reachable.
func (s *Store) PingContext(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// CreateUser inserts a user and returns its id.
func (s *Store) CreateUser(ctx context.Context, username, passwordHash string) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash) VALUES (?, ?)`,
		username, passwordHash)
	if err != nil {
		var sqlErr *sqlite.Error
		if errors.As(err, &sqlErr) && sqlErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return 0, ErrUsernameTaken
		}
		return 0, fmt.Errorf("insert user: %w", err)
	}
	return res.LastInsertId()
}

// CountUsers returns how many users exist.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}
```

## `internal/store/migrate.go`

```go
package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// migrate applies every migrations/*.sql file that has not been applied
// yet, in filename order. Each file runs in its own transaction.
func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// ReadDir returns entries sorted by filename, so 0001 runs before 0002.
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return err
	}

	for _, e := range entries {
		version := strings.TrimSuffix(e.Name(), ".sql")

		applied, err := s.isApplied(ctx, version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		body, err := fs.ReadFile(migrationsFS, "migrations/"+e.Name())
		if err != nil {
			return err
		}
		if err := s.applyMigration(ctx, version, string(body)); err != nil {
			return fmt.Errorf("migration %s: %w", version, err)
		}
	}
	return nil
}

func (s *Store) isApplied(ctx context.Context, version string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&n)
	return n > 0, err
}

func (s *Store) applyMigration(ctx context.Context, version, body string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Rollback after a successful Commit is a harmless no-op, so this
	// one defer covers every early return below.
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, body); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
		return err
	}
	return tx.Commit()
}
```

## `internal/store/store_test.go`

```go
package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func TestOpenMigratesTwice(t *testing.T) {
	s, path := openTestStore(t)
	ctx := context.Background()

	if _, err := s.CreateUser(ctx, "alice", "hash"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	s.Close()

	// Re-opening runs migrate again; it must skip 0001 and keep the data.
	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer s2.Close()

	n, err := s2.CountUsers(ctx)
	if err != nil {
		t.Fatalf("CountUsers: %v", err)
	}
	if n != 1 {
		t.Fatalf("users = %d, want 1", n)
	}
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name     string
		existing []string
		username string
		wantErr  error
	}{
		{name: "new user", username: "alice"},
		{name: "duplicate username", existing: []string{"alice"}, username: "alice", wantErr: ErrUsernameTaken},
		{name: "different username", existing: []string{"alice"}, username: "bob"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := openTestStore(t)
			ctx := context.Background()

			for _, u := range tc.existing {
				if _, err := s.CreateUser(ctx, u, "hash"); err != nil {
					t.Fatalf("seed %q: %v", u, err)
				}
			}

			_, err := s.CreateUser(ctx, tc.username, "hash")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
```

## `internal/server/server.go`

```go
// Package server builds Leviathan's HTTP handler tree: the JSON API
// routes and the embedded web UI.
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/ironsquishy/leviathan/web"
)

// pinger is the only thing the health check needs from the database.
// Declaring it here, where it's used, keeps this package independent of
// the store package and makes it trivial to fake in tests.
type pinger interface {
	PingContext(ctx context.Context) error
}

// New returns the app's root http.Handler.
func New(db pinger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth(db))
	mux.Handle("GET /", http.FileServerFS(web.Dist()))

	return mux
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	DB      string `json:"db"`
}

// handleHealth returns a handler that closes over db.
func handleHealth(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := healthResponse{Status: "ok", Version: buildinfo.Version, DB: "ok"}
		status := http.StatusOK

		if err := db.PingContext(ctx); err != nil {
			resp.Status = "degraded"
			resp.DB = "error"
			status = http.StatusServiceUnavailable
		}

		writeJSON(w, status, resp)
	}
}

// writeJSON sends v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // headers are sent; nothing useful to do on error yet
}
```

## `internal/server/server_test.go`

```go
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeDB satisfies the pinger interface without a real database.
type fakeDB struct{ err error }

func (f fakeDB) PingContext(ctx context.Context) error { return f.err }

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		pingErr    error
		wantCode   int
		wantStatus string
		wantDB     string
	}{
		{name: "db up", pingErr: nil, wantCode: http.StatusOK, wantStatus: "ok", wantDB: "ok"},
		{name: "db down", pingErr: errors.New("disk on fire"), wantCode: http.StatusServiceUnavailable, wantStatus: "degraded", wantDB: "error"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			rec := httptest.NewRecorder()

			New(fakeDB{err: tc.pingErr}).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}

			var body healthResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Status != tc.wantStatus || body.DB != tc.wantDB {
				t.Fatalf("body = %+v, want status=%q db=%q", body, tc.wantStatus, tc.wantDB)
			}
		})
	}
}

func TestRouting(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		wantBody string // substring; "" means don't check
	}{
		{name: "index page", method: http.MethodGet, path: "/", wantCode: http.StatusOK, wantBody: "Leviathan"},
		{name: "health rejects POST", method: http.MethodPost, path: "/api/health", wantCode: http.StatusMethodNotAllowed},
		{name: "missing file", method: http.MethodGet, path: "/nope.js", wantCode: http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			New(fakeDB{}).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tc.wantCode)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body missing %q: %s", tc.wantBody, rec.Body.String())
			}
		})
	}
}
```

## `internal/cli/root.go`

```go
// Package cli defines Leviathan's command-line interface using cobra.
package cli

import "github.com/spf13/cobra"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "leviathan",
		Short:        "Self-hosted game server dashboard",
		SilenceUsage: true,
	}

	// Persistent flags are inherited by every subcommand.
	cmd.PersistentFlags().String("config", "", "path to a TOML config file")

	cmd.AddCommand(newVersionCmd())
	cmd.AddCommand(newServeCmd())

	return cmd
}

func Execute() error {
	return newRootCmd().Execute()
}
```

## `internal/cli/serve.go`

```go
package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/server"
	"github.com/ironsquishy/leviathan/internal/store"
	"github.com/spf13/cobra"
)

func newServeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the Leviathan web server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}

			// An explicit --addr beats the config file and env vars.
			if cmd.Flags().Changed("addr") {
				cfg.Addr, _ = cmd.Flags().GetString("addr")
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return runServer(ctx, cfg, cmd)
		},
	}

	cmd.Flags().String("addr", "", "address to listen on (overrides config)")
	return cmd
}

func runServer(ctx context.Context, cfg config.Config, cmd *cobra.Command) error {
	log := cmd.ErrOrStderr()

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	db, err := store.Open(ctx, filepath.Join(cfg.DataDir, "leviathan.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Fprintf(log, "leviathan listening on %s (data: %s)\n", cfg.Addr, cfg.DataDir)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		fmt.Fprintln(log, "shutting down...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
```

## `.gitignore` addition

```
# Local dev data dir
/data/
```
