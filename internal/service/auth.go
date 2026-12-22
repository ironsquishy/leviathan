package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/store"
)

// SessionTTL is how long a login lasts before the user must sign in again.
const SessionTTL = 7 * 24 * time.Hour

// minPasswordLen follows NIST SP 800-63B: length matters more than rules.
const minPasswordLen = 12

var (
	// ErrInvalidCredentials is returned for a wrong username OR password.
	// Never say which one was wrong; that tells attackers which usernames exist.
	ErrInvalidCredentials = errors.New("invalid username or password")

	// ErrWeakPassword is returned when a new password is too short.
	ErrWeakPassword = fmt.Errorf("password must be at least %d characters", minPasswordLen)

	// ErrInvalidUsername is returned for empty or oversized usernames.
	ErrInvalidUsername = errors.New("username must be 1-32 characters with no spaces")
)

// authStore is what Auth needs from the database layer.
type authStore interface {
	CreateUser(ctx context.Context, username, passwordHash, role string) (int64, error)
	UserCredentials(ctx context.Context, username string) (store.User, string, error)
	CreateSession(ctx context.Context, tokenHash string, userID int64, now, expires time.Time) error
	SessionUser(ctx context.Context, tokenHash string, now time.Time) (store.User, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	SetPasswordHash(ctx context.Context, id int64, hash string) error
	DeleteUserSessions(ctx context.Context, userID int64) (int64, error)
	GetTOTP(ctx context.Context, userID int64) (store.TOTP, error)
	DeleteTOTP(ctx context.Context, userID int64) error
}

// Auth handles accounts, logging in and out, and checking sessions.
type Auth struct {
	store authStore
	audit recorder
	codes *TwoFactor // checks 2FA codes; nil in CLI commands, which never log in
	now   func() time.Time
}

// NewAuth returns an Auth service backed by s.
func NewAuth(s authStore) *Auth {
	return &Auth{store: s, audit: nopRecorder{}, now: time.Now}
}

// WithAudit records logins, logouts and new accounts in r.
func (a *Auth) WithAudit(r recorder) *Auth {
	a.audit = r
	return a
}

// WithTwoFactor lets accounts with 2FA log in, by checking their codes
// with t. Without it their logins fail, rather than skip the code.
func (a *Auth) WithTwoFactor(t *TwoFactor) *Auth {
	a.codes = t
	return a
}

// dummyHash is checked when a username doesn't exist, so a missing user
// takes as long as a wrong password and timing can't reveal which it was.
var dummyHash, _ = auth.HashPassword("leviathan-timing-equalizer")

// CreateUser validates and stores a new account with the given role. Used
// by the CLI today and by an admin screen later.
func (a *Auth) CreateUser(ctx context.Context, username, password string, role Role) (User, error) {
	username, err := checkUsername(username)
	if err != nil {
		return User{}, err
	}
	if err := checkPassword(password); err != nil {
		return User{}, err
	}
	if !role.Valid() {
		return User{}, ErrInvalidRole
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, err
	}

	id, err := a.store.CreateUser(ctx, username, hash, string(role))
	if err != nil {
		return User{}, err // store.ErrUsernameTaken passes through for errors.Is
	}
	a.audit.Record(ctx, Entry{Action: ActionUserCreate, Target: username, Detail: "role " + string(role)})

	return User{ID: id, Username: username, Role: role, CreatedAt: a.now().UTC()}, nil
}

// Login checks a username and password and, if they match, starts a new
// session. It returns the raw session token for the cookie.
//
// code is only needed for accounts with 2FA on. Without it they get
// ErrCodeRequired, and the caller asks for the code and tries again with
// all three. Nothing is remembered between the two tries.
func (a *Auth) Login(ctx context.Context, username, password, code string) (string, User, error) {
	su, hash, err := a.store.UserCredentials(ctx, username)
	if errors.Is(err, store.ErrNotFound) {
		_ = auth.VerifyPassword(password, dummyHash)
		a.audit.Record(ctx, Entry{Action: ActionLoginFailed, Actor: shorten(username), Detail: "unknown username"})
		return "", User{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", User{}, err
	}

	if err := auth.VerifyPassword(password, hash); err != nil {
		if errors.Is(err, auth.ErrMismatch) {
			a.audit.Record(ctx, Entry{Action: ActionLoginFailed, Actor: su.Username, ActorID: su.ID, Detail: "wrong passphrase"})
			return "", User{}, ErrInvalidCredentials
		}

		return "", User{}, fmt.Errorf("verify password: %w", err)
	}

	detail, err := a.checkCode(ctx, toUser(su), code)
	if errors.Is(err, ErrWrongCode) || errors.Is(err, ErrTooManyTries) {
		a.audit.Record(ctx, Entry{Action: ActionLoginFailed, Actor: su.Username, ActorID: su.ID, Detail: "wrong 2FA code"})
	}
	if err != nil {
		return "", User{}, err
	}

	token, err := auth.NewToken()

	if err != nil {
		return "", User{}, err
	}

	now := a.now()

	if err := a.store.CreateSession(ctx, auth.HashToken(token), su.ID, now, now.Add(SessionTTL)); err != nil {
		return "", User{}, err
	}
	a.audit.Record(ctx, Entry{Action: ActionLogin, Actor: su.Username, ActorID: su.ID, Detail: detail})

	return token, toUser(su), nil
}

// checkCode is the second step of a login. It does nothing for accounts
// without 2FA. detail is a note for the audit log.
func (a *Auth) checkCode(ctx context.Context, u User, code string) (detail string, err error) {
	row, err := a.store.GetTOTP(ctx, u.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !row.Confirmed) {
		return "", nil // 2FA is off
	}
	if err != nil {
		return "", err
	}

	if a.codes == nil {
		return "", errors.New("two-factor login is on, but nothing here can check codes")
	}
	if strings.TrimSpace(code) == "" {
		return "", ErrCodeRequired
	}
	recovery, err := a.codes.useCode(ctx, u, row, code)
	if err != nil {
		return "", err
	}
	if recovery {
		return "used a recovery code", nil
	}
	return "", nil
}

// Authenticate returns the user who owns token, or ErrUnauthenticated if
// the token is unknown or expired.
func (a *Auth) Authenticate(ctx context.Context, token string) (User, error) {
	su, err := a.store.SessionUser(ctx, auth.HashToken(token), a.now())
	if errors.Is(err, store.ErrNotFound) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, err
	}
	return toUser(su), nil
}

// Logout ends the session for token.
func (a *Auth) Logout(ctx context.Context, token string) error {
	if err := a.store.DeleteSession(ctx, auth.HashToken(token)); err != nil {
		return err
	}
	a.audit.Record(ctx, Entry{Action: ActionLogout})
	return nil
}

// shorten caps a name typed at the login form, so a huge made-up username
// can't bloat the audit log.
func shorten(s string) string {
	const maxLen = 64
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	return string([]rune(s)[:maxLen]) + "…"
}

func toUser(su store.User) User {
	return User{ID: su.ID, Username: su.Username, Role: Role(su.Role), CreatedAt: su.CreatedAt}
}

// SetPassword sets username's password and logs them out everywhere. It
// skips permission checks, so only the CLI calls it: it's the way back in
// for an Admiral who forgot theirs.
func (a *Auth) SetPassword(ctx context.Context, username, password string) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	su, _, err := a.store.UserCredentials(ctx, username)
	if err != nil {
		return err // store.ErrNotFound for an unknown name
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := a.store.SetPasswordHash(ctx, su.ID, hash); err != nil {
		return err
	}
	if _, err := a.store.DeleteUserSessions(ctx, su.ID); err != nil {
		return err
	}

	a.audit.Record(ctx, Entry{Action: ActionUserPassphraseReset, Target: su.Username})
	return nil
}

// ResetTwoFactor turns 2FA off for username and logs them out everywhere.
// Like SetPassword it skips permission checks, so only the CLI calls it:
// it's the way back in after losing the phone and the recovery codes.
func (a *Auth) ResetTwoFactor(ctx context.Context, username string) error {
	su, _, err := a.store.UserCredentials(ctx, username)
	if err != nil {
		return err // store.ErrNotFound for an unknown name
	}
	row, err := a.store.GetTOTP(ctx, su.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !row.Confirmed) {
		return ErrTwoFactorOff
	}
	if err != nil {
		return err
	}

	if err := a.store.DeleteTOTP(ctx, su.ID); err != nil {
		return err
	}
	if _, err := a.store.DeleteUserSessions(ctx, su.ID); err != nil {
		return err
	}

	a.audit.Record(ctx, Entry{Action: ActionTwoFactorReset, Target: su.Username})
	return nil
}

// checkUsername trims username and checks it's 1-32 characters with no
// spaces.
func checkUsername(username string) (string, error) {
	username = strings.TrimSpace(username)

	if username == "" || utf8.RuneCountInString(username) > 32 || strings.ContainsAny(username, " \t\n") {
		return "", ErrInvalidUsername
	}

	return username, nil
}

// checkPassword enforces the minimum length.
func checkPassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLen {
		return ErrWeakPassword
	}
	return nil
}
