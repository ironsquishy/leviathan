package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrTOTPEnabled means the user already finished setting up 2FA.
var ErrTOTPEnabled = errors.New("two-factor login is already on")

// TOTP is a row from the user_totp table.
type TOTP struct {
	Secret    []byte // encrypted; the service layer opens it
	Confirmed bool   // false while setup isn't finished
	LastStep  int64  // time step of the last code used
}

// GetTOTP returns a user's 2FA row, or ErrNotFound if they never started.
func (s *Store) GetTOTP(ctx context.Context, userID int64) (TOTP, error) {
	var t TOTP
	query := `SELECT secret, confirmed_at IS NOT NULL, last_step FROM user_totp WHERE user_id = ?`

	err := s.db.QueryRowContext(ctx, query, userID).Scan(&t.Secret, &t.Confirmed, &t.LastStep)
	if errors.Is(err, sql.ErrNoRows) {
		return TOTP{}, ErrNotFound
	}
	if err != nil {
		return TOTP{}, fmt.Errorf("get totp: %w", err)
	}
	return t, nil
}

// SavePendingTOTP stores the secret of a new setup, replacing an earlier
// unfinished one. It returns ErrTOTPEnabled if 2FA is already on, so a
// working secret is never overwritten.
func (s *Store) SavePendingTOTP(ctx context.Context, userID int64, secret []byte) error {
	// An "upsert": insert, or update the row that's already there. When
	// the WHERE doesn't match, nothing changes and no row is affected.
	query := `INSERT INTO user_totp (user_id, secret) VALUES (?, ?)
		ON CONFLICT (user_id) DO UPDATE SET secret = excluded.secret
		WHERE confirmed_at IS NULL`

	res, err := s.db.ExecContext(ctx, query, userID, secret)
	if err != nil {
		return fmt.Errorf("save totp: %w", err)
	}
	if err := mustAffectOne(res); errors.Is(err, ErrNotFound) {
		return ErrTOTPEnabled
	} else if err != nil {
		return err
	}
	return nil
}

// ConfirmTOTP turns 2FA on and stores the recovery code hashes, both or
// neither. secret must be the one that was checked: if another setup
// replaced it meanwhile, nothing changes and it returns ErrNotFound.
func (s *Store) ConfirmTOTP(ctx context.Context, userID int64, secret []byte, step int64, now time.Time, codeHashes []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("confirm totp: %w", err)
	}
	defer tx.Rollback() // does nothing after a successful Commit

	res, err := tx.ExecContext(ctx, `UPDATE user_totp SET confirmed_at = ?, last_step = ?
		WHERE user_id = ? AND secret = ? AND confirmed_at IS NULL`,
		now.UTC().Format(timeFormat), step, userID, secret)
	if err != nil {
		return fmt.Errorf("confirm totp: %w", err)
	}
	if err := mustAffectOne(res); err != nil {
		return err
	}

	for _, h := range codeHashes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, code_hash) VALUES (?, ?)`, userID, h); err != nil {
			return fmt.Errorf("save recovery code: %w", err)
		}
	}
	return tx.Commit()
}

// DeleteTOTP turns 2FA off: the secret and all recovery codes go. Doing it
// when 2FA is already off is not an error.
func (s *Store) DeleteTOTP(ctx context.Context, userID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("delete totp: %w", err)
	}
	defer tx.Rollback()

	for _, query := range []string{
		`DELETE FROM recovery_codes WHERE user_id = ?`,
		`DELETE FROM user_totp WHERE user_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, query, userID); err != nil {
			return fmt.Errorf("delete totp: %w", err)
		}
	}
	return tx.Commit()
}

// CountRecoveryCodes returns how many unused recovery codes a user has.
func (s *Store) CountRecoveryCodes(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM recovery_codes WHERE user_id = ?`, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count recovery codes: %w", err)
	}
	return n, nil
}

// UseTOTPStep marks the code of one time step as used. It returns
// ErrNotFound if that step, or a later one, was used already. The check
// and the update are one statement, so of two logins sending the same code
// at the same moment only one gets in.
func (s *Store) UseTOTPStep(ctx context.Context, userID, step int64) error {
	query := `UPDATE user_totp SET last_step = ?
		WHERE user_id = ? AND last_step < ? AND confirmed_at IS NOT NULL`

	res, err := s.db.ExecContext(ctx, query, step, userID, step)
	if err != nil {
		return fmt.Errorf("use totp code: %w", err)
	}
	return mustAffectOne(res)
}

// UseRecoveryCode deletes one of the user's recovery codes, so it works
// only once. It returns ErrNotFound if codeHash isn't one of them.
func (s *Store) UseRecoveryCode(ctx context.Context, userID int64, codeHash string) error {
	query := `DELETE FROM recovery_codes WHERE user_id = ? AND code_hash = ?`

	res, err := s.db.ExecContext(ctx, query, userID, codeHash)
	if err != nil {
		return fmt.Errorf("use recovery code: %w", err)
	}
	return mustAffectOne(res)
}
