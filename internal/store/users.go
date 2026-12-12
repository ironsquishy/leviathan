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

// User is a row from the users table.
type User struct {
	ID        int64
	Username  string
	CreatedAt time.Time
}

// ErrUsernameTaken is returned by CreateUser when the username already exists.
var ErrUsernameTaken = errors.New("username already taken")

// UserCredentials returns the user and password hash for username, or
// ErrNotFound. Only the login flow should call this.
func (s *Store) UserCredentials(ctx context.Context, username string) (User, string, error) {
	var (
		u       User
		hash    string
		created string
	)

	query := `SELECT id, username, created_at, password_hash FROM users WHERE username = ?`

	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Username, &created, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", ErrNotFound
	}

	if err != nil {
		return User{}, "", fmt.Errorf("get user credentials: %w", err)
	}

	if u.CreatedAt, err = time.Parse(timeFormat, created); err != nil {
		return User{}, "", fmt.Errorf("parse created_at: %w", err)
	}

	return u, hash, nil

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

// CountUsers returns how many users exist.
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
