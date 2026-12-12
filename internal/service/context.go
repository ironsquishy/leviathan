package service

import (
	"context"
	"errors"
)

// ErrUnauthenticated means the request has no logged-in user.
var ErrUnauthenticated = errors.New("not logged in")

// ctxKey is unexported, so no other package can read or overwrite the
// value stored under it. Using a plain string key would risk collisions.
type ctxKey struct{}

// WithUser returns a copy of ctx that carries u as the logged-in user.
func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// UserFrom returns the logged-in user from ctx, if any.
func UserFrom(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(ctxKey{}).(User)
	return u, ok
}

// requireUser returns the logged-in user or ErrUnauthenticated.
func requireUser(ctx context.Context) (User, error) {
	u, ok := UserFrom(ctx)

	if !ok {
		return User{}, ErrUnauthenticated
	}
	return u, nil
}
