package auth

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}

	tests := []struct {
		name     string
		password string
		encoded  string
		wantErr  error // nil = match; ErrMismatch = wrong password
		anyErr   bool  // true = some non-mismatch error expected
	}{
		{name: "correct password", password: "correct horse battery staple", encoded: hash},
		{name: "wrong password", password: "Tr0ub4dor&3", encoded: hash, wantErr: ErrMismatch},
		{name: "empty password", password: "", encoded: hash, wantErr: ErrMismatch},
		{name: "garbage hash", password: "x", encoded: "not-a-hash", anyErr: true},
		{name: "bcrypt hash is unsupported", password: "x", encoded: "$2a$10$abcdefghijklmnopqrstuv", anyErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyPassword(tc.password, tc.encoded)
			switch {
			case tc.anyErr:
				if err == nil || errors.Is(err, ErrMismatch) {
					t.Fatalf("err = %v, want a format error", err)
				}
			case !errors.Is(err, tc.wantErr):
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	a, _ := HashPassword("same")
	b, _ := HashPassword("same")
	if a == b {
		t.Fatal("two hashes of the same password are identical; salt is not random")
	}
}

func TestTokens(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewToken()

	if a == b {
		t.Fatal("tokens repeat")
	}
	if len(a) != 43 { // 32 bytes, base64url without padding
		t.Fatalf("token length = %d, want 43", len(a))
	}
	if HashToken(a) != HashToken(a) || HashToken(a) == HashToken(b) {
		t.Fatal("HashToken is not deterministic and distinct")
	}
	if strings.Contains(HashToken(a), a) {
		t.Fatal("hash contains the raw token")
	}
}

func TestNewPassphrase(t *testing.T) {
	pattern := regexp.MustCompile(`^[a-z2-9]{4}-[a-z2-9]{4}-[a-z2-9]{4}-[a-z2-9]{4}$`)
	seen := map[string]bool{}
	for range 100 {
		p, err := NewPassphrase()
		if err != nil {
			t.Fatal(err)
		}
		if !pattern.MatchString(p) || strings.ContainsAny(p, "01ilo") {
			t.Fatalf("passphrase %q has the wrong shape or look-alike letters", p)
		}
		if seen[p] {
			t.Fatalf("passphrase %q came up twice", p)
		}
		seen[p] = true
	}
}
