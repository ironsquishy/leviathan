package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/ratelimit"
	"github.com/ironsquishy/leviathan/internal/store"
)

// recoveryCodeCount is how many recovery codes a user gets.
const recoveryCodeCount = 10

// appCodeLen is the length of a code from an authenticator app. Recovery
// codes are longer, which is how the two are told apart.
const appCodeLen = 6

// Wrong passphrases and codes allowed per user before a pause. Six digits
// are only a million options, so guessing has to be slow.
const (
	maxTwoFactorFails   = 5
	twoFactorFailWindow = 15 * time.Minute
)

var (
	// ErrWrongCode covers wrong, expired and already used codes.
	ErrWrongCode = errors.New("that code is wrong or was already used; wait for the next one")

	// ErrCodeRequired means the passphrase was right, but the account has
	// 2FA on and no code came with it.
	ErrCodeRequired = errors.New("enter the code from your authenticator app")

	// ErrTwoFactorOff means 2FA isn't on for this account.
	ErrTwoFactorOff = errors.New("two-factor login isn't on")

	// ErrNoSetup means a code came in before a setup was started.
	ErrNoSetup = errors.New("start the two-factor setup first")

	// ErrTooManyTries means too many wrong passphrases or codes.
	ErrTooManyTries = errors.New("too many wrong tries, wait 15 minutes")
)

// twoFactorStore is what TwoFactor needs from the database layer.
type twoFactorStore interface {
	credentialStore
	GetTOTP(ctx context.Context, userID int64) (store.TOTP, error)
	SavePendingTOTP(ctx context.Context, userID int64, secret []byte) error
	ConfirmTOTP(ctx context.Context, userID int64, secret []byte, step int64, now time.Time, codeHashes []string) error
	DeleteTOTP(ctx context.Context, userID int64) error
	CountRecoveryCodes(ctx context.Context, userID int64) (int, error)
	UseTOTPStep(ctx context.Context, userID, step int64) error
	UseRecoveryCode(ctx context.Context, userID int64, codeHash string) error
}

// sealer encrypts TOTP secrets for storage; auth.Box is the real one.
type sealer interface {
	Seal(plain []byte, label string) ([]byte, error)
	Open(sealed []byte, label string) ([]byte, error)
}

// TwoFactor lets users set up two-factor login (2FA) for themselves, and
// checks their codes when they log in (see Auth.WithTwoFactor).
type TwoFactor struct {
	store twoFactorStore
	box   sealer
	audit recorder
	fails *ratelimit.Limiter
	now   func() time.Time
}

// NewTwoFactor returns a TwoFactor service that encrypts secrets with box.
func NewTwoFactor(s twoFactorStore, box sealer) *TwoFactor {
	return &TwoFactor{
		store: s,
		box:   box,
		audit: nopRecorder{},
		fails: ratelimit.New(maxTwoFactorFails, twoFactorFailWindow),
		now:   time.Now,
	}
}

// WithAudit records turning 2FA on and off in r.
func (t *TwoFactor) WithAudit(r recorder) *TwoFactor {
	t.audit = r
	return t
}

// TwoFactorStatus is what the account screen shows.
type TwoFactorStatus struct {
	Enabled           bool
	RecoveryCodesLeft int
}

// TwoFactorSetup is what an authenticator app needs. Both hold the same
// secret: URI as a link to draw as a QR code, Secret to type in by hand.
type TwoFactorSetup struct {
	Secret string
	URI    string
}

// Status reports whether the logged-in user has 2FA on.
func (t *TwoFactor) Status(ctx context.Context) (TwoFactorStatus, error) {
	me, err := requireUser(ctx)
	if err != nil {
		return TwoFactorStatus{}, err
	}

	row, err := t.store.GetTOTP(ctx, me.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !row.Confirmed) {
		return TwoFactorStatus{}, nil
	}
	if err != nil {
		return TwoFactorStatus{}, err
	}
	left, err := t.store.CountRecoveryCodes(ctx, me.ID)
	if err != nil {
		return TwoFactorStatus{}, err
	}
	return TwoFactorStatus{Enabled: true, RecoveryCodesLeft: left}, nil
}

// Begin starts a setup and returns the secret for the authenticator app.
// 2FA stays off until Confirm proves the app works, so a failed scan
// can't lock anyone out. It asks for the passphrase, so someone at an
// unlocked browser can't tie the account to their own phone.
func (t *TwoFactor) Begin(ctx context.Context, passphrase string) (TwoFactorSetup, error) {
	me, err := requireUser(ctx)
	if err != nil {
		return TwoFactorSetup{}, err
	}
	if err := t.checkPassphrase(ctx, me, passphrase); err != nil {
		return TwoFactorSetup{}, err
	}

	secret, err := auth.NewTOTPSecret()
	if err != nil {
		return TwoFactorSetup{}, err
	}
	sealed, err := t.box.Seal(secret, totpLabel(me.ID))
	if err != nil {
		return TwoFactorSetup{}, fmt.Errorf("encrypt totp secret: %w", err)
	}
	if err := t.store.SavePendingTOTP(ctx, me.ID, sealed); err != nil {
		return TwoFactorSetup{}, err // store.ErrTOTPEnabled if it's already on
	}

	return TwoFactorSetup{
		Secret: auth.EncodeTOTPSecret(secret),
		URI:    auth.TOTPURI(me.Username, secret),
	}, nil
}

// Confirm finishes a setup with a code from the app. It turns 2FA on and
// returns the recovery codes, which are shown once and stored as hashes.
func (t *TwoFactor) Confirm(ctx context.Context, code string) ([]string, error) {
	me, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}

	row, err := t.store.GetTOTP(ctx, me.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrNoSetup
	}
	if err != nil {
		return nil, err
	}
	if row.Confirmed {
		return nil, store.ErrTOTPEnabled
	}

	if err := t.allow(me); err != nil {
		return nil, err
	}
	step, ok, err := t.matchTOTP(me, row, code)
	if err != nil {
		return nil, err
	}
	if !ok {
		t.fails.Fail(failKey(me))
		return nil, ErrWrongCode
	}

	codes := make([]string, 0, recoveryCodeCount)
	hashes := make([]string, 0, recoveryCodeCount)
	for range recoveryCodeCount {
		c, err := auth.NewPassphrase()
		if err != nil {
			return nil, err
		}
		codes = append(codes, c)
		// A plain SHA-256 is enough here, unlike for passwords: these are
		// random and far too long to guess.
		hashes = append(hashes, auth.HashToken(c))
	}

	err = t.store.ConfirmTOTP(ctx, me.ID, row.Secret, step, t.now(), hashes)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrNoSetup // another setup replaced this one meanwhile
	}
	if err != nil {
		return nil, err
	}

	t.fails.Reset(failKey(me))
	t.audit.Record(ctx, Entry{Action: ActionTwoFactorEnable, Target: me.Username})
	return codes, nil
}

// Disable turns 2FA off. It needs the passphrase and a code, so a stolen
// session isn't enough. A recovery code works too, for a lost phone.
func (t *TwoFactor) Disable(ctx context.Context, passphrase, code string) error {
	me, err := requireUser(ctx)
	if err != nil {
		return err
	}

	row, err := t.store.GetTOTP(ctx, me.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !row.Confirmed) {
		return ErrTwoFactorOff
	}
	if err != nil {
		return err
	}

	if err := t.checkPassphrase(ctx, me, passphrase); err != nil {
		return err
	}
	if _, err := t.useCode(ctx, me, row, code); err != nil {
		return err
	}

	if err := t.store.DeleteTOTP(ctx, me.ID); err != nil {
		return err
	}
	t.fails.Reset(failKey(me))
	t.audit.Record(ctx, Entry{Action: ActionTwoFactorDisable, Target: me.Username})
	return nil
}

// allow returns ErrTooManyTries while u is paused for wrong tries.
func (t *TwoFactor) allow(u User) error {
	if ok, _ := t.fails.Allow(failKey(u)); !ok {
		return ErrTooManyTries
	}
	return nil
}

// checkPassphrase checks u's passphrase, counting wrong ones.
func (t *TwoFactor) checkPassphrase(ctx context.Context, u User, passphrase string) error {
	if err := t.allow(u); err != nil {
		return err
	}
	err := verifyPassphrase(ctx, t.store, u, passphrase)
	if errors.Is(err, ErrWrongPassphrase) {
		t.fails.Fail(failKey(u))
	}
	return err
}

// matchTOTP decrypts the stored secret and checks code against it.
func (t *TwoFactor) matchTOTP(u User, row store.TOTP, code string) (step int64, ok bool, err error) {
	secret, err := t.box.Open(row.Secret, totpLabel(u.ID))
	if err != nil {
		return 0, false, fmt.Errorf("two-factor secret of %s: %w", u.Username, err)
	}
	step, ok = auth.VerifyTOTP(secret, cleanCode(code), t.now(), row.LastStep)
	return step, ok, nil
}

// totpLabel ties an encrypted secret to its user (see auth.Box.Seal).
func totpLabel(userID int64) string {
	return "totp:" + strconv.FormatInt(userID, 10)
}

func failKey(u User) string { return strconv.FormatInt(u.ID, 10) }

// cleanCode forgives how people type codes: apps show "123 456", and
// phones like to start with a capital letter.
func cleanCode(code string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
}

// useCode checks a code from the app, or a recovery code, and uses it up
// so it can't work twice. recovery reports which kind it was. row is u's
// 2FA row, which must be confirmed.
func (t *TwoFactor) useCode(ctx context.Context, u User, row store.TOTP, code string) (recovery bool, err error) {
	// Codes have their own count, taken before checking: someone who knows
	// the passphrase could otherwise send thousands of guesses at once.
	key := "code:" + failKey(u)
	if !t.fails.Take(key) {
		return false, ErrTooManyTries
	}

	code = cleanCode(code)
	if len(code) == appCodeLen {
		step, ok, err := t.matchTOTP(u, row, code)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, ErrWrongCode
		}
		err = t.store.UseTOTPStep(ctx, u.ID, step)
		if errors.Is(err, store.ErrNotFound) {
			return false, ErrWrongCode // another request just used it
		}
		if err != nil {
			return false, err
		}
	} else {
		// This path never decrypts anything, so recovery codes still work
		// if secret.key is lost.
		err := t.store.UseRecoveryCode(ctx, u.ID, auth.HashToken(code))
		if errors.Is(err, store.ErrNotFound) {
			return false, ErrWrongCode
		}
		if err != nil {
			return false, err
		}
		recovery = true
	}

	t.fails.Reset(key)
	return recovery, nil
}
