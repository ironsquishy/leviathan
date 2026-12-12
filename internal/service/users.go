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
	CreatedAt time.Time
}

// userStore is what Users needs from the database layer.
type userStore interface {
	ListUsers(ctx context.Context) ([]store.User, error)
}

// Users is the user-management service.
type Users struct {
	store userStore
}

// NewUsers returns a Users service backed by s.
func NewUsers(s userStore) *Users {
	return &Users{store: s}
}

// List returns every user, oldest first.
func (u *Users) List(ctx context.Context) ([]User, error) {
	if _, err := requireUser(ctx); err != nil {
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
