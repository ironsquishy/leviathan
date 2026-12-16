package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUserCredentials(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	if _, err := s.CreateUser(ctx, "alice", "the-hash", "CAPTAIN"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		username string
		wantHash string
		wantErr  error
	}{
		{name: "existing user", username: "alice", wantHash: "the-hash"},
		{name: "unknown user", username: "mallory", wantErr: ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, hash, err := s.UserCredentials(ctx, tc.username)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if hash != tc.wantHash {
				t.Fatalf("hash = %q, want %q", hash, tc.wantHash)
			}
			if tc.wantErr == nil && u.Username != tc.username {
				t.Fatalf("username = %q, want %q", u.Username, tc.username)
			}
		})
	}
}

func TestSessions(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	id, err := s.CreateUser(ctx, "alice", "hash", "CAPTAIN")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateSession(ctx, "live", id, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateSession(ctx, "old", id, now.Add(-2*time.Hour), now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		token   string
		at      time.Time
		wantErr error
	}{
		{name: "valid session", token: "live", at: now},
		{name: "expired session", token: "old", at: now, wantErr: ErrNotFound},
		{name: "valid session after expiry", token: "live", at: now.Add(2 * time.Hour), wantErr: ErrNotFound},
		{name: "unknown token", token: "nope", at: now, wantErr: ErrNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := s.SessionUser(ctx, tc.token, tc.at)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && u.ID != id {
				t.Fatalf("user id = %d, want %d", u.ID, id)
			}
		})
	}

	t.Run("delete expired", func(t *testing.T) {
		n, err := s.DeleteExpiredSessions(ctx, now)
		if err != nil || n != 1 {
			t.Fatalf("deleted %d (err %v), want 1", n, err)
		}
	})

	t.Run("logout", func(t *testing.T) {
		if err := s.DeleteSession(ctx, "live"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.SessionUser(ctx, "live", now); !errors.Is(err, ErrNotFound) {
			t.Fatalf("after logout err = %v, want ErrNotFound", err)
		}
		if err := s.DeleteSession(ctx, "live"); err != nil {
			t.Fatalf("second logout should be harmless, got %v", err)
		}
	})
}
