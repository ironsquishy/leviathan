package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/store"
)

type fakeStore struct {
	users []store.User
	err   error
}

func (f fakeStore) ListUsers(ctx context.Context) ([]store.User, error) {
	return f.users, f.err
}

func TestUsersList(t *testing.T) {
	created := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	errDB := errors.New("db down")

	loggedIn := WithUser(context.Background(), User{ID: 1, Username: "alice", Role: RoleAdmiral})

	tests := []struct {
		name    string
		ctx     context.Context
		store   fakeStore
		want    int
		wantErr error
	}{
		{name: "not logged in", ctx: context.Background(), wantErr: ErrUnauthenticated},
		{name: "no users", ctx: loggedIn, store: fakeStore{}, want: 0},
		{name: "maps rows", ctx: loggedIn, store: fakeStore{users: []store.User{{ID: 1, Username: "alice", CreatedAt: created}}}, want: 1},
		{name: "passes errors through", ctx: loggedIn, store: fakeStore{err: errDB}, wantErr: errDB},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewUsers(tc.store).List(tc.ctx)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if len(got) != tc.want {
				t.Fatalf("len = %d, want %d", len(got), tc.want)
			}
		})
	}
}
