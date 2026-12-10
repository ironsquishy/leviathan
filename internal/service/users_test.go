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

	tests := []struct {
		name    string
		store   fakeStore
		want    int
		wantErr error
	}{
		{name: "no users", store: fakeStore{}, want: 0},
		{name: "maps rows", store: fakeStore{users: []store.User{{ID: 1, Username: "alice", CreatedAt: created}}}, want: 1},
		{name: "passes errors through", store: fakeStore{err: errDB}, wantErr: errDB},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewUsers(tc.store).List(context.Background())

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if len(got) != tc.want {
				t.Fatalf("len = %d, want %d", len(got), tc.want)
			}
		})
	}
}
