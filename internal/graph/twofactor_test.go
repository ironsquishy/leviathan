package graph

import (
	"context"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeTwoFactor satisfies twoFactorService.
type fakeTwoFactor struct{ err error }

func (f fakeTwoFactor) Status(context.Context) (service.TwoFactorStatus, error) {
	return service.TwoFactorStatus{Enabled: true, RecoveryCodesLeft: 9}, f.err
}
func (f fakeTwoFactor) Begin(context.Context, string) (service.TwoFactorSetup, error) {
	return service.TwoFactorSetup{Secret: "ABC", URI: "otpauth://totp/x"}, f.err
}
func (f fakeTwoFactor) Confirm(context.Context, string) ([]string, error) {
	return []string{"one", "two"}, f.err
}
func (f fakeTwoFactor) Disable(context.Context, string, string) error { return f.err }

func TestTwoFactorResolvers(t *testing.T) {
	tests := []struct{ query, want string }{
		{`{ twoFactor { enabled recoveryCodesLeft } }`, `{"twoFactor":{"enabled":true,"recoveryCodesLeft":9}}`},
		{`mutation { beginTwoFactor(passphrase: "p") { secret uri } }`, `{"beginTwoFactor":{"secret":"ABC","uri":"otpauth://totp/x"}}`},
		{`mutation { confirmTwoFactor(code: "123456") }`, `{"confirmTwoFactor":["one","two"]}`},
		{`mutation { disableTwoFactor(passphrase: "p", code: "123456") }`, `{"disableTwoFactor":true}`},
	}
	for _, tc := range tests {
		h := NewHandler(&Resolver{TwoFactor: fakeTwoFactor{}}, Options{})
		if resp := do(t, context.Background(), h, tc.query); len(resp.Errors) > 0 || string(resp.Data) != tc.want {
			t.Errorf("%s\n got %s %+v\nwant %s", tc.query, resp.Data, resp.Errors, tc.want)
		}

		// Service errors reach the client.
		h = NewHandler(&Resolver{TwoFactor: fakeTwoFactor{err: service.ErrTooManyTries}}, Options{})
		if resp := do(t, context.Background(), h, tc.query); len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "too many") {
			t.Errorf("%s: errors = %+v", tc.query, resp.Errors)
		}
	}
}
