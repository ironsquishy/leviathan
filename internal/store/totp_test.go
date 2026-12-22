package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTOTP(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	bob, err := s.CreateUser(ctx, "bob", "hash", "CREW")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.GetTOTP(ctx, bob); !errors.Is(err, ErrNotFound) {
		t.Fatalf("before setup: err = %v, want ErrNotFound", err)
	}

	// Starting again replaces an unfinished setup.
	for _, secret := range []string{"first", "second"} {
		if err := s.SavePendingTOTP(ctx, bob, []byte(secret)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.GetTOTP(ctx, bob)
	if err != nil || string(got.Secret) != "second" || got.Confirmed {
		t.Fatalf("pending = %+v, %v", got, err)
	}

	// Confirming with the replaced secret changes nothing.
	if err := s.ConfirmTOTP(ctx, bob, []byte("first"), 5, now, []string{"h1"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old secret: err = %v, want ErrNotFound", err)
	}
	if n, _ := s.CountRecoveryCodes(ctx, bob); n != 0 {
		t.Fatalf("a failed confirm left %d recovery codes", n)
	}

	if err := s.ConfirmTOTP(ctx, bob, []byte("second"), 5, now, []string{"h1", "h2"}); err != nil {
		t.Fatalf("ConfirmTOTP: %v", err)
	}
	if got, _ := s.GetTOTP(ctx, bob); !got.Confirmed || got.LastStep != 5 {
		t.Errorf("confirmed = %+v", got)
	}
	if n, err := s.CountRecoveryCodes(ctx, bob); n != 2 || err != nil {
		t.Errorf("recovery codes = %d, %v; want 2", n, err)
	}
	if ok, _ := s.HasRecoveryCode(ctx, bob, "h1"); !ok {
		t.Error("h1 not found")
	}
	if ok, _ := s.HasRecoveryCode(ctx, bob+1, "h1"); ok {
		t.Error("another user could use bob's recovery code")
	}

	// A working secret is never overwritten.
	if err := s.SavePendingTOTP(ctx, bob, []byte("third")); !errors.Is(err, ErrTOTPEnabled) {
		t.Errorf("start while on: err = %v, want ErrTOTPEnabled", err)
	}

	if err := s.DeleteTOTP(ctx, bob); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetTOTP(ctx, bob); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete: err = %v", err)
	}
	if n, _ := s.CountRecoveryCodes(ctx, bob); n != 0 {
		t.Errorf("%d recovery codes left after delete", n)
	}
}
