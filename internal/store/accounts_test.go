package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPasswordsAndDeleteUser(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

	owner, _ := s.CreateUser(ctx, "owner", "hash", "ADMIRAL")
	bob, err := s.CreateUser(ctx, "bob", "old", "CREW")
	if err != nil {
		t.Fatal(err)
	}

	// New password hash.
	if err := s.SetPasswordHash(ctx, bob, "new"); err != nil {
		t.Fatal(err)
	}
	if _, hash, _ := s.UserCredentials(ctx, "bob"); hash != "new" {
		t.Errorf("hash = %q, want new", hash)
	}
	if err := s.SetPasswordHash(ctx, 999, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown id: err = %v", err)
	}

	// Logging out everywhere.
	for _, tok := range []string{"t1", "t2"} {
		if err := s.CreateSession(ctx, tok, bob, now, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CreateSession(ctx, "owner-t", owner, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if n, err := s.DeleteUserSessions(ctx, bob); n != 2 || err != nil {
		t.Fatalf("DeleteUserSessions = %d, %v; want 2", n, err)
	}
	if _, err := s.SessionUser(ctx, "owner-t", now); err != nil {
		t.Errorf("owner's session was removed too: %v", err)
	}

	// Deleting keeps bob's audit entries, without the link to him.
	if _, err := s.InsertAuditEvent(ctx, AuditEvent{At: now, ActorID: bob, ActorName: "bob", Action: "auth.login"}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, bob); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if _, err := s.GetUser(ctx, bob); !errors.Is(err, ErrNotFound) {
		t.Errorf("bob still there: %v", err)
	}
	events, _ := s.ListAuditEvents(ctx, AuditFilter{Limit: 10})
	if len(events) != 1 || events[0].ActorName != "bob" || events[0].ActorID != 0 {
		t.Errorf("audit after delete = %+v", events)
	}

	// The Admiral can't be deleted.
	if err := s.DeleteUser(ctx, owner); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting the admiral: err = %v, want ErrNotFound", err)
	}
}
