package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/store"
)

// ErrSelf means the action can't be done to your own account.
var ErrSelf = errors.New("you can't do that to your own account")

// ErrWrongPassphrase means the current passphrase given was wrong.
var ErrWrongPassphrase = errors.New("current passphrase is wrong")

// NewAccount is a user plus the one-time passphrase to hand them. The
// passphrase is shown once and never stored, only its hash.
type NewAccount struct {
	User       User
	Passphrase string
}

// Create makes a new account with a random passphrase. It needs
// users.manage, and role must be below the caller's: an Admiral can add
// Captains, a Captain can add Operators, Crew and Visitors.
func (u *Users) Create(ctx context.Context, username string, role Role) (NewAccount, error) {
	me, err := requirePermission(ctx, PermUsersManage)
	if err != nil {
		return NewAccount{}, err
	}
	username, err = checkUsername(username)
	if err != nil {
		return NewAccount{}, err
	}
	if !role.Valid() {
		return NewAccount{}, ErrInvalidRole
	}
	if !me.Role.Outranks(role) {
		return NewAccount{}, ErrOutranked
	}

	pass, hash, err := newPassphrase()
	if err != nil {
		return NewAccount{}, err
	}
	id, err := u.store.CreateUser(ctx, username, hash, string(role))
	if err != nil {
		return NewAccount{}, err // store.ErrUsernameTaken passes through
	}
	created, err := u.store.GetUser(ctx, id)
	if err != nil {
		return NewAccount{}, err
	}

	u.audit.Record(ctx, Entry{Action: ActionUserCreate, Target: username, Detail: "role " + string(role)})
	return NewAccount{User: toUser(created), Passphrase: pass}, nil
}

// ResetPassphrase gives user id a new random passphrase and logs them out
// everywhere. Use it when a friend forgets theirs. Same rules as Create.
func (u *Users) ResetPassphrase(ctx context.Context, id int64) (NewAccount, error) {
	target, err := u.manageable(ctx, id)
	if err != nil {
		return NewAccount{}, err
	}

	pass, hash, err := newPassphrase()
	if err != nil {
		return NewAccount{}, err
	}
	if err := u.store.SetPasswordHash(ctx, id, hash); err != nil {
		return NewAccount{}, err
	}
	if _, err := u.store.DeleteUserSessions(ctx, id); err != nil {
		return NewAccount{}, err
	}

	u.audit.Record(ctx, Entry{Action: ActionUserPassphraseReset, Target: target.Username})
	return NewAccount{User: toUser(target), Passphrase: pass}, nil
}

// Delete removes user id and ends their sessions. Servers they created
// stay. Same rules as Create; the Admiral can't be deleted.
func (u *Users) Delete(ctx context.Context, id int64) error {
	target, err := u.manageable(ctx, id)
	if err != nil {
		return err
	}
	if err := u.store.DeleteUser(ctx, id); err != nil {
		return err
	}

	u.audit.Record(ctx, Entry{Action: ActionUserDelete, Target: target.Username, Detail: "was " + target.Role})
	return nil
}

// ChangePassphrase lets the logged-in user pick a new passphrase. The
// current one must be right. All their sessions end, this one included,
// so a stolen session can't outlive the change; they log in again.
func (u *Users) ChangePassphrase(ctx context.Context, current, next string) error {
	me, err := requireUser(ctx)
	if err != nil {
		return err
	}
	if err := checkPassword(next); err != nil {
		return err
	}

	if err := verifyPassphrase(ctx, u.store, me, current); err != nil {
		return err
	}

	newHash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	if err := u.store.SetPasswordHash(ctx, me.ID, newHash); err != nil {
		return err
	}
	if _, err := u.store.DeleteUserSessions(ctx, me.ID); err != nil {
		return err
	}

	u.audit.Record(ctx, Entry{Action: ActionUserPassphraseChange, Target: me.Username})
	return nil
}

// credentialStore looks up a password hash.
type credentialStore interface {
	UserCredentials(ctx context.Context, username string) (store.User, string, error)
}

// verifyPassphrase checks that passphrase is u's current one, and returns
// ErrWrongPassphrase if not. Sensitive changes ask for it again, because a
// session only proves someone logged in on this browser at some point.
func verifyPassphrase(ctx context.Context, s credentialStore, u User, passphrase string) error {
	_, hash, err := s.UserCredentials(ctx, u.Username)
	if err != nil {
		return err
	}
	err = auth.VerifyPassword(passphrase, hash)
	if errors.Is(err, auth.ErrMismatch) {
		return ErrWrongPassphrase
	}
	if err != nil {
		return fmt.Errorf("verify passphrase: %w", err)
	}
	return nil
}

// manageable loads user id and checks the caller may manage them: they
// need users.manage, it can't be themselves or the Admiral, and the
// target's role must be below theirs.
func (u *Users) manageable(ctx context.Context, id int64) (store.User, error) {
	me, err := requirePermission(ctx, PermUsersManage)
	if err != nil {
		return store.User{}, err
	}
	if id == me.ID {
		return store.User{}, ErrSelf
	}

	target, err := u.store.GetUser(ctx, id)
	if err != nil {
		return store.User{}, err // store.ErrNotFound for an unknown id
	}
	if Role(target.Role) == RoleAdmiral {
		return store.User{}, ErrAdmiralAccount
	}
	if !me.Role.Outranks(Role(target.Role)) {
		return store.User{}, ErrOutranked
	}
	return target, nil
}

// newPassphrase returns a random passphrase and its hash.
func newPassphrase() (pass, hash string, err error) {
	pass, err = auth.NewPassphrase()
	if err != nil {
		return "", "", err
	}
	hash, err = auth.HashPassword(pass)
	if err != nil {
		return "", "", err
	}
	return pass, hash, nil
}
