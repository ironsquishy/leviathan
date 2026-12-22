package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// User is a row from the users table.
type User struct {
	ID        int64
	Username  string
	Role      string // e.g. "ADMIN"; the service layer checks the value
	CreatedAt time.Time
}

var (
	// ErrUsernameTaken is returned by CreateUser when the username already exists.
	ErrUsernameTaken = errors.New("username already taken")

	// ErrAdmiralExists means the install already has its one Admiral.
	ErrAdmiralExists = errors.New("there is already an Admiral")
)

// roleAdmiral is the owner role, which the database allows only once.
const roleAdmiral = "ADMIRAL"

// UserCredentials returns the user and password hash for username, or
// ErrNotFound. Only the login flow should call this.
func (s *Store) UserCredentials(ctx context.Context, username string) (User, string, error) {
	var (
		u       User
		hash    string
		created string
	)

	query := `SELECT id, username, role, created_at, password_hash FROM users WHERE username = ?`

	err := s.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Username, &u.Role, &created, &hash)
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
func (s *Store) CreateUser(ctx context.Context, username string, passwordHash string, role string) (int64, error) {
	query := `INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`

	res, err := s.db.ExecContext(ctx, query, username, passwordHash, role)

	if err != nil {
		var sqlErr *sqlite.Error

		if errors.As(err, &sqlErr) && sqlErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			// Both UNIQUE rules give the same code; the message names the column.
			if strings.Contains(sqlErr.Error(), "users.role") {
				return 0, ErrAdmiralExists
			}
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
	query := `SELECT id, username, role, created_at FROM users ORDER BY id`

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

		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &created); err != nil {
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

// GetUser returns one user by id, or ErrNotFound.
func (s *Store) GetUser(ctx context.Context, id int64) (User, error) {
	var (
		u       User
		created string
	)

	query := `SELECT id, username, role, created_at FROM users WHERE id = ?`

	err := s.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Username, &u.Role, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}

	if u.CreatedAt, err = time.Parse(timeFormat, created); err != nil {
		return User{}, fmt.Errorf("parse created_at: %w", err)
	}

	return u, nil
}

// SetUserRole changes a user's role. It returns ErrNotFound for an
// unknown id. The change applies to the user's very next request, because
// every request loads the role fresh with the session. It never touches
// the Admiral role; use TransferAdmiral for that.
func (s *Store) SetUserRole(ctx context.Context, id int64, role string) error {
	if role == roleAdmiral {
		return ErrAdmiralExists
	}

	query := `UPDATE users SET role = ? WHERE id = ? AND role <> 'ADMIRAL'`

	res, err := s.db.ExecContext(ctx, query, role, id)
	if err != nil {
		return fmt.Errorf("set user role: %w", err)
	}

	return mustAffectOne(res) // ErrNotFound also when id is the Admiral
}

// TransferAdmiral makes user id the Admiral and the old Admiral a Captain.
// Both changes happen in one transaction, so there's never zero or two.
func (s *Store) TransferAdmiral(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transfer admiral: %w", err)
	}
	defer tx.Rollback() // does nothing after a successful Commit

	if _, err := tx.ExecContext(ctx, `UPDATE users SET role = 'CAPTAIN' WHERE role = 'ADMIRAL'`); err != nil {
		return fmt.Errorf("transfer admiral: %w", err)
	}

	res, err := tx.ExecContext(ctx, `UPDATE users SET role = 'ADMIRAL' WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("transfer admiral: %w", err)
	}
	if err := mustAffectOne(res); err != nil {
		return err // unknown id: Rollback restores the old Admiral
	}

	return tx.Commit()
}

// SetPasswordHash replaces a user's password hash. It returns ErrNotFound
// for an unknown id.
func (s *Store) SetPasswordHash(ctx context.Context, id int64, hash string) error {
	query := `UPDATE users SET password_hash = ? WHERE id = ?`

	res, err := s.db.ExecContext(ctx, query, hash, id)
	if err != nil {
		return fmt.Errorf("set password: %w", err)
	}

	return mustAffectOne(res)
}

// DeleteUser removes a user. Their sessions go too (ON DELETE CASCADE);
// servers they created and their audit entries stay, without the link.
// It never deletes the Admiral: that returns ErrNotFound, like an unknown
// id.
func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = ? AND role <> 'ADMIRAL'`

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	return mustAffectOne(res)
}
