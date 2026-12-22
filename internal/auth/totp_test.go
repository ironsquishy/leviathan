package auth

import (
	"strings"
	"testing"
	"time"
)

// rfcSecret and the codes below come from RFC 6238, appendix B. The RFC
// lists 8 digits; a 6-digit code is the last 6 of those.
var rfcSecret = []byte("12345678901234567890")

func TestTOTPCodeMatchesRFC(t *testing.T) {
	tests := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"}, // keeps the leading zero
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, tc := range tests {
		if got := TOTPCode(rfcSecret, time.Unix(tc.unix, 0)); got != tc.want {
			t.Errorf("code at %d = %s, want %s", tc.unix, got, tc.want)
		}
	}
}

func TestVerifyTOTP(t *testing.T) {
	now := time.Unix(1234567890, 0)
	step := now.Unix() / 30
	codeAt := func(offset time.Duration) string { return TOTPCode(rfcSecret, now.Add(offset)) }

	tests := []struct {
		name     string
		code     string
		lastStep int64
		want     bool
	}{
		{"current code", codeAt(0), 0, true},
		{"one period old", codeAt(-30 * time.Second), 0, true},
		{"one period early", codeAt(30 * time.Second), 0, true},
		{"two periods old", codeAt(-60 * time.Second), 0, false},
		{"already used", codeAt(0), step, false},
		{"next one after a used one", codeAt(30 * time.Second), step, true},
		{"empty", "", 0, false},
		{"too short", codeAt(0)[:5], 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := VerifyTOTP(rfcSecret, tc.code, now, tc.lastStep); ok != tc.want {
				t.Fatalf("ok = %v, want %v", ok, tc.want)
			}
		})
	}

	if got, _ := VerifyTOTP(rfcSecret, codeAt(0), now, 0); got != step {
		t.Errorf("step = %d, want %d", got, step)
	}
}

func TestTOTPSecretAndURI(t *testing.T) {
	a, err := NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewTOTPSecret()
	if len(a) != 20 || string(a) == string(b) {
		t.Fatalf("secrets must be 20 random bytes, got %d", len(a))
	}

	want := "otpauth://totp/Leviathan:alice?issuer=Leviathan&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	if got := TOTPURI("alice", rfcSecret); got != want {
		t.Errorf("uri =\n%s\nwant\n%s", got, want)
	}
	// Odd names can't break out of the label.
	if got := TOTPURI("a?secret=x/b", rfcSecret); strings.Count(got, "?") != 1 {
		t.Errorf("username not escaped: %s", got)
	}
}
