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

// ipKey is the context key for the client's IP address.
type ipKey struct{}

// WithClientIP returns a copy of ctx that carries the IP address the
// request came from, for the audit log.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipKey{}, ip)
}

// ClientIPFrom returns the IP stored by WithClientIP, or "" (for example
// in a CLI command).
func ClientIPFrom(ctx context.Context) string {
	ip, _ := ctx.Value(ipKey{}).(string)
	return ip
}

// requireUser returns the logged-in user or ErrUnauthenticated.
func requireUser(ctx context.Context) (User, error) {
	u, ok := UserFrom(ctx)

	if !ok {
		return User{}, ErrUnauthenticated
	}
	return u, nil
}
