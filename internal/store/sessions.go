package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CreateSession stores a session for userID that expires at expires.
func (s *Store) CreateSession(ctx context.Context, tokenHash string, userID int64, now, expires time.Time) error {
	query := `INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query, tokenHash, userID, now.UTC().Format(timeFormat), expires.UTC().Format(timeFormat))

	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

// SessionUser returns the user who owns an unexpired session, or ErrNotFound.
func (s *Store) SessionUser(ctx context.Context, tokenHash string, now time.Time) (User, error) {
	var (
		u       User
		created string
	)

	query := `
		SELECT u.id, u.username, u.role, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`

	err := s.db.QueryRowContext(ctx, query, tokenHash, now.UTC().Format(timeFormat)).Scan(&u.ID, &u.Username, &u.Role, &created)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}

	if err != nil {
		return User{}, fmt.Errorf("get session user: %w", err)
	}

	if u.CreatedAt, err = time.Parse(timeFormat, created); err != nil {
		return User{}, fmt.Errorf("parse created_at: %w", err)
	}

	return u, nil
}

// DeleteSession removes a session. Deleting one that doesn't exist is not
// an error, so logging out twice is harmless.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM sessions WHERE token_hash = ?`

	if _, err := s.db.ExecContext(ctx, query, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

// DeleteExpiredSessions removes every session that expired before now and
// returns how many were removed.
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	query := `DELETE FROM sessions WHERE expires_at <= ?`

	res, err := s.db.ExecContext(ctx, query, now.UTC().Format(timeFormat))

	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}

	return res.RowsAffected()
}

// DeleteUserSessions logs a user out everywhere and returns how many
// sessions were removed.
func (s *Store) DeleteUserSessions(ctx context.Context, id int64) (int64, error) {
	query := `DELETE FROM sessions WHERE user_id = ?`

	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return 0, fmt.Errorf("delete user sessions: %w", err)
	}

	return res.RowsAffected()
}
