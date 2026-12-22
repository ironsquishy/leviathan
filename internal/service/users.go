// Package service holds Leviathan's business logic. GraphQL resolvers and
// CLI commands call into here; this is where permission checks will live.
package service

import (
	"context"
	"time"

	"github.com/ironsquishy/leviathan/internal/store"
)

// User is a dashboard account as the rest of the app sees it.
// It deliberately has no password hash.
type User struct {
	ID        int64
	Username  string
	Role      Role
	CreatedAt time.Time
}

// userStore is what Users needs from the database layer.
type userStore interface {
	ListUsers(ctx context.Context) ([]store.User, error)
	GetUser(ctx context.Context, id int64) (store.User, error)
	SetUserRole(ctx context.Context, id int64, role string) error
	CreateUser(ctx context.Context, username, passwordHash, role string) (int64, error)
	UserCredentials(ctx context.Context, username string) (store.User, string, error)
	SetPasswordHash(ctx context.Context, id int64, hash string) error
	DeleteUser(ctx context.Context, id int64) error
	DeleteUserSessions(ctx context.Context, userID int64) (int64, error)
}

// Users is the user-management service.
type Users struct {
	store userStore
	audit recorder
}

// NewUsers returns a Users service backed by s.
func NewUsers(s userStore) *Users {
	return &Users{store: s, audit: nopRecorder{}}
}

// WithAudit records role changes in r.
func (u *Users) WithAudit(r recorder) *Users {
	u.audit = r
	return u
}

// List returns every user, oldest first.
func (u *Users) List(ctx context.Context) ([]User, error) {
	if _, err := requirePermission(ctx, PermUsersView); err != nil {
		return nil, err
	}

	rows, err := u.store.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]User, 0, len(rows))
	for _, r := range rows {
		users = append(users, toUser(r))
	}
	return users, nil
}

// SetRole changes a user's role and returns the updated user. It needs
// users.manage (Admiral or Captain), and both the user's current role and
// the new one must be below the caller's (ErrOutranked). Nobody can make
// or unmake the Admiral here; that's ErrAdmiralRole.
func (u *Users) SetRole(ctx context.Context, id int64, role Role) (User, error) {
	me, err := requirePermission(ctx, PermUsersManage)
	if err != nil {
		return User{}, err
	}
	if !role.Valid() {
		return User{}, ErrInvalidRole
	}
	if role == RoleAdmiral {
		return User{}, ErrAdmiralRole
	}

	target, err := u.store.GetUser(ctx, id)
	if err != nil {
		return User{}, err // store.ErrNotFound for an unknown id
	}
	if Role(target.Role) == RoleAdmiral {
		return User{}, ErrAdmiralRole
	}
	if !me.Role.Outranks(Role(target.Role)) || !me.Role.Outranks(role) {
		return User{}, ErrOutranked
	}

	if err := u.store.SetUserRole(ctx, id, string(role)); err != nil {
		return User{}, err
	}
	u.audit.Record(ctx, Entry{Action: ActionUserRole, Target: target.Username, Detail: target.Role + " → " + string(role)})

	target.Role = string(role)
	return toUser(target), nil
}
