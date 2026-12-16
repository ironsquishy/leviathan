package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestUserRoles(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	owner, err := s.CreateUser(ctx, "owner", "hash", "ADMIRAL")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.CreateUser(ctx, "bob", "hash", "VISITOR")
	if err != nil {
		t.Fatal(err)
	}

	// The partial unique index allows only one Admiral.
	if _, err := s.CreateUser(ctx, "second", "hash", "ADMIRAL"); !errors.Is(err, ErrAdmiralExists) {
		t.Fatalf("second Admiral: err = %v, want ErrAdmiralExists", err)
	}
	if _, err := s.CreateUser(ctx, "bob", "hash", "VISITOR"); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("same name: err = %v, want ErrUsernameTaken", err)
	}

	u, err := s.GetUser(ctx, bob)
	if err != nil || u.Username != "bob" || u.Role != "VISITOR" {
		t.Fatalf("GetUser = %+v, %v", u, err)
	}
	if _, err := s.GetUser(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetUser(999) err = %v, want ErrNotFound", err)
	}

	if err := s.SetUserRole(ctx, bob, "OPERATOR"); err != nil {
		t.Fatalf("SetUserRole: %v", err)
	}
	if err := s.SetUserRole(ctx, 999, "CREW"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetUserRole(999) err = %v, want ErrNotFound", err)
	}
	if err := s.SetUserRole(ctx, owner, "CREW"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetUserRole on the Admiral err = %v, want ErrNotFound", err)
	}
	if err := s.SetUserRole(ctx, bob, "ADMIRAL"); !errors.Is(err, ErrAdmiralExists) {
		t.Fatalf("SetUserRole to ADMIRAL err = %v, want ErrAdmiralExists", err)
	}

	// Sessions carry the current role, so a change applies at once.
	now := time.Now()
	if err := s.CreateSession(ctx, "token", bob, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	su, err := s.SessionUser(ctx, "token", now)
	if err != nil || su.Role != "OPERATOR" {
		t.Fatalf("SessionUser = %+v, %v; want role OPERATOR", su, err)
	}
}

func TestTransferAdmiral(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	owner, _ := s.CreateUser(ctx, "owner", "hash", "ADMIRAL")
	bob, _ := s.CreateUser(ctx, "bob", "hash", "CREW")

	// An unknown id must leave everything as it was.
	if err := s.TransferAdmiral(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown id: err = %v, want ErrNotFound", err)
	}
	if u, _ := s.GetUser(ctx, owner); u.Role != "ADMIRAL" {
		t.Fatalf("failed transfer changed the owner to %s", u.Role)
	}

	if err := s.TransferAdmiral(ctx, bob); err != nil {
		t.Fatalf("TransferAdmiral: %v", err)
	}
	newOwner, _ := s.GetUser(ctx, bob)
	oldOwner, _ := s.GetUser(ctx, owner)
	if newOwner.Role != "ADMIRAL" || oldOwner.Role != "CAPTAIN" {
		t.Fatalf("roles = %s (bob), %s (owner); want ADMIRAL, CAPTAIN", newOwner.Role, oldOwner.Role)
	}
}
