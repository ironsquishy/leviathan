// migrationFS holds every SQL file in migrations/, compiled into the binary
// so a fresh install needs no extra files on disk.
package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// migrate brings the database schema up to date. It applies each
// migrations/*.sql file that is not yet recorded in schema_migrations,
// in filename order (0001, 0002, …). Running it again is a no-op.
func (s *Store) migrate(ctx context.Context) error {
	query := `CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		)`

	_, err := s.db.ExecContext(ctx, query)

	if err != nil {
		return fmt.Errorf("create schema_migration: %w", err)
	}

	// ReadDir returns entries sorted by filename, so 0001 runs before 0002.
	entries, err := fs.ReadDir(migrationFS, "migrations")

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

		body, err := fs.ReadFile(migrationFS, "migrations/"+e.Name())

		if err != nil {
			return err
		}

		if err := s.applyMigration(ctx, version, string(body)); err != nil {
			return fmt.Errorf("migration %s: %w", version, err)
		}
	}

	return nil
}

// isApplied reports whether the migration with the given version
// (the filename without ".sql") has already been recorded.
func (s *Store) isApplied(ctx context.Context, version string) (bool, error) {
	var n int

	query := `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`

	err := s.db.QueryRowContext(ctx, query, version).Scan(&n)

	return n > 0, err
}

// applyMigration runs one migration's SQL and records its version in a
// single transaction, so a failure leaves the database unchanged.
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

	query := `INSERT INTO schema_migrations (version) VALUES (?)`

	if _, err := tx.ExecContext(ctx, query, version); err != nil {
		return err
	}

	return tx.Commit()
}
