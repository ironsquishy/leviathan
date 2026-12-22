package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/store"
)

// newTestAuth returns an Auth backed by a real temporary database and a
// clock the test controls.
func newTestAuth(t *testing.T) (*Auth, *time.Time) {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	a := NewAuth(db)
	a.now = func() time.Time { return now }
	return a, &now
}

const goodPassword = "correct horse battery staple"

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		wantErr  error
	}{
		{name: "valid", username: "alice", password: goodPassword},
		{name: "short password", username: "bob", password: "hunter2", wantErr: ErrWeakPassword},
		{name: "empty username", username: "  ", password: goodPassword, wantErr: ErrInvalidUsername},
		{name: "username with space", username: "a b", password: goodPassword, wantErr: ErrInvalidUsername},
		{name: "too long username", username: strings.Repeat("x", 33), password: goodPassword, wantErr: ErrInvalidUsername},
		{name: "duplicate", username: "taken", password: goodPassword, wantErr: store.ErrUsernameTaken},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newTestAuth(t)
			ctx := context.Background()
			if _, err := a.CreateUser(ctx, "taken", goodPassword, RoleVisitor); err != nil {
				t.Fatal(err)
			}

			_, err := a.CreateUser(ctx, tc.username, tc.password, RoleVisitor)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		wantErr  error
	}{
		{name: "correct", username: "alice", password: goodPassword},
		{name: "wrong password", username: "alice", password: "wrong password!!", wantErr: ErrInvalidCredentials},
		{name: "unknown user gets the same error", username: "mallory", password: goodPassword, wantErr: ErrInvalidCredentials},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newTestAuth(t)
			ctx := context.Background()
			if _, err := a.CreateUser(ctx, "alice", goodPassword, RoleVisitor); err != nil {
				t.Fatal(err)
			}

			token, u, err := a.Login(ctx, tc.username, tc.password, "")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if token != "" {
					t.Fatal("failed login returned a token")
				}
				return
			}
			if token == "" || u.Username != "alice" {
				t.Fatalf("token=%q user=%+v", token, u)
			}
		})
	}
}

func TestSessionLifecycle(t *testing.T) {
	a, now := newTestAuth(t)
	ctx := context.Background()
	if _, err := a.CreateUser(ctx, "alice", goodPassword, RoleVisitor); err != nil {
		t.Fatal(err)
	}
	token, _, err := a.Login(ctx, "alice", goodPassword, "")
	if err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		name    string
		advance time.Duration
		logout  bool
		wantErr error
	}{
		{name: "fresh session works", wantErr: nil},
		{name: "still valid after 6 days", advance: 6 * 24 * time.Hour},
		{name: "expired after 7 days", advance: 25 * time.Hour, wantErr: ErrUnauthenticated},
	}

	for _, st := range steps {
		*now = now.Add(st.advance)
		u, err := a.Authenticate(ctx, token)
		if !errors.Is(err, st.wantErr) {
			t.Fatalf("%s: err = %v, want %v", st.name, err, st.wantErr)
		}
		if st.wantErr == nil && u.Username != "alice" {
			t.Fatalf("%s: user = %+v", st.name, u)
		}
	}

	t.Run("logout ends the session", func(t *testing.T) {
		a, _ := newTestAuth(t)
		if _, err := a.CreateUser(ctx, "bob", goodPassword, RoleVisitor); err != nil {
			t.Fatal(err)
		}
		tok, _, _ := a.Login(ctx, "bob", goodPassword, "")
		if err := a.Logout(ctx, tok); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Authenticate(ctx, tok); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("after logout err = %v, want ErrUnauthenticated", err)
		}
	})
}

func TestUserContext(t *testing.T) {
	if _, ok := UserFrom(context.Background()); ok {
		t.Fatal("empty context has a user")
	}
	ctx := WithUser(context.Background(), User{ID: 3, Username: "carol"})
	if u, ok := UserFrom(ctx); !ok || u.Username != "carol" {
		t.Fatalf("UserFrom = %+v, %v", u, ok)
	}
}

func TestSetPassword(t *testing.T) {
	a, _ := newTestAuth(t)
	rec := &fakeRecorder{}
	a.WithAudit(rec)
	ctx := context.Background()
	if _, err := a.CreateUser(ctx, "owner", goodPassword, RoleAdmiral); err != nil {
		t.Fatal(err)
	}
	token, _, _ := a.Login(ctx, "owner", goodPassword, "")
	rec.entries = nil

	const next = "a brand new passphrase"
	if err := a.SetPassword(ctx, "owner", next); err != nil {
		t.Fatalf("SetPassword: %v", err)
	}
	if _, _, err := a.Login(ctx, "owner", next, ""); err != nil {
		t.Errorf("new passphrase doesn't work: %v", err)
	}
	if _, err := a.Authenticate(ctx, token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("old session still works: %v", err)
	}
	if got := rec.summary()[0]; got != "user.passphrase_reset owner" {
		t.Errorf("recorded %q", got)
	}

	if err := a.SetPassword(ctx, "owner", "short"); !errors.Is(err, ErrWeakPassword) {
		t.Errorf("short: err = %v", err)
	}
	if err := a.SetPassword(ctx, "nobody", next); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("unknown user: err = %v", err)
	}
}
