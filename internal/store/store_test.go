package store

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func openTestStore(t *testing.T) (*Store, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")

	s, err := Open(context.Background(), path)

	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	t.Cleanup(func() { s.Close() })

	return s, path
}

func TestOpenMigrationTwice(t *testing.T) {
	s, path := openTestStore(t)

	ctx := context.Background()

	if _, err := s.CreateUser(ctx, "alice", "hash", "CAPTAIN"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	s.Close()

	// Re-opening runs migrate again; it must skip 0001 and keep the data.
	s2, err := Open(ctx, path)

	if err != nil {
		t.Fatalf("second Open: %v", err)
	}

	defer s2.Close()

	n, err := s2.CountUsers(ctx)

	if err != nil {
		t.Fatalf("CountUser: %v", err)
	}

	if n != 1 {
		t.Fatalf("users = %d, want 1", n)
	}
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name     string
		existing []string
		username string
		wantErr  error
	}{
		{name: "new user", username: "alice"},
		{name: "duplicate username", existing: []string{"alice"}, username: "alice", wantErr: ErrUsernameTaken},
		{name: "different username", existing: []string{"alice"}, username: "bob"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := openTestStore(t)
			ctx := context.Background()

			for _, u := range tc.existing {
				if _, err := s.CreateUser(ctx, u, "hash", "CAPTAIN"); err != nil {
					t.Fatalf("seed %q: %v", u, err)
				}
			}

			_, err := s.CreateUser(ctx, tc.username, "hash", "CAPTAIN")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestListUsers(t *testing.T) {
	tests := []struct {
		name string
		seed []string
		want []string
	}{
		{name: "empty", seed: nil, want: nil},
		{name: "keeps insert order", seed: []string{"alice", "bob"}, want: []string{"alice", "bob"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := openTestStore(t)
			ctx := context.Background()

			for _, u := range tc.seed {
				if _, err := s.CreateUser(ctx, u, "hash", "CAPTAIN"); err != nil {
					t.Fatalf("seed %q: %v", u, err)
				}
			}

			users, err := s.ListUsers(ctx)
			if err != nil {
				t.Fatalf("ListUsers: %v", err)
			}

			var got []string
			for _, u := range users {
				if u.CreatedAt.IsZero() {
					t.Errorf("user %q has zero CreatedAt", u.Username)
				}
				got = append(got, u.Username)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("usernames = %v, want %v", got, tc.want)
			}
		})
	}
}
