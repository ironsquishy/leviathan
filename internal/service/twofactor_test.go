package service

import (
	"context"
	"encoding/base32"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/store"
)

// twoFactorTest is a TwoFactor service with a clock the test controls,
// and a request logged in as the crew member "deckhand".
type twoFactorTest struct {
	accountsTest
	tf  *TwoFactor
	now *time.Time
	me  context.Context
}

func newTwoFactorTest(t *testing.T) twoFactorTest {
	t.Helper()
	a := newAccountsTest(t)
	box, err := auth.OpenBox(filepath.Join(t.TempDir(), "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	tf := NewTwoFactor(a.st, box).WithAudit(a.rec)
	tf.now = func() time.Time { return now }
	return twoFactorTest{accountsTest: a, tf: tf, now: &now, me: a.ctx(a.crew)}
}

// code is what the authenticator app shows now for a setup.
func (x twoFactorTest) code(t *testing.T, s TwoFactorSetup) string {
	t.Helper()
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s.Secret)
	if err != nil {
		t.Fatalf("secret %q isn't base32: %v", s.Secret, err)
	}
	return auth.TOTPCode(secret, *x.now)
}

// enable runs the whole setup and returns it with the recovery codes.
func (x twoFactorTest) enable(t *testing.T) (TwoFactorSetup, []string) {
	t.Helper()
	setup, err := x.tf.Begin(x.me, goodPassword)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	codes, err := x.tf.Confirm(x.me, x.code(t, setup))
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	return setup, codes
}

func TestTwoFactorSetup(t *testing.T) {
	x := newTwoFactorTest(t)

	if _, err := x.tf.Confirm(x.me, "123456"); !errors.Is(err, ErrNoSetup) {
		t.Errorf("confirm before begin: err = %v, want ErrNoSetup", err)
	}
	if _, err := x.tf.Begin(x.me, "not my passphrase"); !errors.Is(err, ErrWrongPassphrase) {
		t.Errorf("wrong passphrase: err = %v", err)
	}

	setup, err := x.tf.Begin(x.me, goodPassword)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if !strings.HasPrefix(setup.URI, "otpauth://totp/Leviathan:deckhand?") || !strings.Contains(setup.URI, setup.Secret) {
		t.Errorf("uri = %s", setup.URI)
	}
	if row, _ := x.st.GetTOTP(x.me, x.crew.ID); strings.Contains(string(row.Secret), setup.Secret) || len(row.Secret) <= 20 {
		t.Error("the secret isn't encrypted in the database")
	}

	// Still off: nothing is on until a code proves the app works.
	if st, err := x.tf.Status(x.me); err != nil || st.Enabled {
		t.Fatalf("status before confirm = %+v, %v", st, err)
	}
	if _, err := x.tf.Confirm(x.me, "abcdef"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("wrong code: err = %v", err)
	}

	// Apps show "123 456"; the space is fine.
	code := x.code(t, setup)
	recovery, err := x.tf.Confirm(x.me, code[:3]+" "+code[3:])
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if len(recovery) != 10 || !passphrasePattern.MatchString(recovery[0]) {
		t.Errorf("recovery codes = %q", recovery)
	}
	if st, _ := x.tf.Status(x.me); !st.Enabled || st.RecoveryCodesLeft != 10 {
		t.Errorf("status = %+v", st)
	}
	if got := x.rec.summary(); !slices.Equal(got, []string{"2fa.enable deckhand"}) {
		t.Errorf("recorded %q", got)
	}

	// It can't be set up again while it's on.
	if _, err := x.tf.Begin(x.me, goodPassword); !errors.Is(err, store.ErrTOTPEnabled) {
		t.Errorf("begin while on: err = %v", err)
	}
	// Nor does it turn on for anyone else.
	if st, _ := x.tf.Status(x.ctx(x.owner)); st.Enabled {
		t.Error("2FA is on for the owner too")
	}
}

func TestTwoFactorDisable(t *testing.T) {
	x := newTwoFactorTest(t)
	if err := x.tf.Disable(x.me, goodPassword, "123456"); !errors.Is(err, ErrTwoFactorOff) {
		t.Fatalf("disable while off: err = %v", err)
	}
	setup, recovery := x.enable(t)

	// The code used for the setup can't be used a second time.
	if err := x.tf.Disable(x.me, goodPassword, x.code(t, setup)); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("reused code: err = %v, want ErrWrongCode", err)
	}

	*x.now = x.now.Add(30 * time.Second) // the app shows a new code
	if err := x.tf.Disable(x.me, "not my passphrase", x.code(t, setup)); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong passphrase: err = %v", err)
	}
	if err := x.tf.Disable(x.me, goodPassword, x.code(t, setup)); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if st, _ := x.tf.Status(x.me); st.Enabled {
		t.Error("still on after Disable")
	}

	// Old recovery codes are gone, and a new one works for a lost phone.
	_, fresh := x.enable(t)
	if err := x.tf.Disable(x.me, goodPassword, recovery[0]); !errors.Is(err, ErrWrongCode) {
		t.Errorf("old recovery code: err = %v", err)
	}
	if err := x.tf.Disable(x.me, goodPassword, strings.ToUpper(fresh[3])); err != nil {
		t.Errorf("recovery code: %v", err)
	}
}

func TestTwoFactorLimitsGuessing(t *testing.T) {
	x := newTwoFactorTest(t)
	setup, _ := x.enable(t)
	*x.now = x.now.Add(30 * time.Second)

	for range maxTwoFactorFails {
		if err := x.tf.Disable(x.me, goodPassword, "abcdef"); !errors.Is(err, ErrWrongCode) {
			t.Fatalf("err = %v, want ErrWrongCode", err)
		}
	}
	// Now even the right code is refused.
	if err := x.tf.Disable(x.me, goodPassword, x.code(t, setup)); !errors.Is(err, ErrTooManyTries) {
		t.Fatalf("err = %v, want ErrTooManyTries", err)
	}
}

func TestTwoFactorNeedsLogin(t *testing.T) {
	x := newTwoFactorTest(t)
	anon := context.Background()
	_, statusErr := x.tf.Status(anon)
	_, beginErr := x.tf.Begin(anon, goodPassword)
	_, confirmErr := x.tf.Confirm(anon, "123456")
	for name, err := range map[string]error{
		"status": statusErr, "begin": beginErr, "confirm": confirmErr,
		"disable": x.tf.Disable(anon, goodPassword, "123456"),
	} {
		if !errors.Is(err, ErrUnauthenticated) {
			t.Errorf("%s: err = %v, want ErrUnauthenticated", name, err)
		}
	}
}
