// Package store owns Leviathan's SQLite database: opening it, migrating
// the schema, and the queries the rest of the app uses.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type User struct {
	ID        int64
	Username  string
	CreatedAt time.Time
}

// ErrUsernameTaken is returned by CreateUser when the username already exists.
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
func (s *Store) CreateUser(ctx context.Context, username string, passwordHash string) (int64, error) {
	query := `INSERT INTO users (username, password_hash) VALUES (?, ?)`

	res, err := s.db.ExecContext(ctx, query, username, passwordHash)

	if err != nil {
		var sqlErr *sqlite.Error

		if errors.As(err, &sqlErr) && sqlErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return 0, ErrUsernameTaken
		}

		return 0, fmt.Errorf("insert user: %w", err)
	}

	return res.LastInsertId()
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	query := `SELECT COUNT(*) FROM users`

	err := s.db.QueryRowContext(ctx, query).Scan(&n)

	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}

	return n, nil
}

// ListUsers returns every user, oldest first.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	query := `SELECT id, username, created_at FROM users ORDER BY id`

	rows, err := s.db.QueryContext(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var (
			u       User
			created string
		)

		if err := rows.Scan(&u.ID, &u.Username, &created); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		u.CreatedAt, err = time.Parse(time.RFC3339, created)

		if err != nil {
			return nil, fmt.Errorf("parse created_at for user %d: %w", u.ID, err)
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}
