package service

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/ironsquishy/leviathan/internal/auth"
	"github.com/ironsquishy/leviathan/internal/store"
)

// accountsTest is a database with an Admiral, a Captain and a Crew member.
type accountsTest struct {
	st                   *store.Store
	users                *Users
	rec                  *fakeRecorder
	owner, captain, crew User
}

func newAccountsTest(t *testing.T) accountsTest {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	add := func(name string, role Role) User {
		hash, _ := auth.HashPassword(goodPassword)
		id, err := st.CreateUser(context.Background(), name, hash, string(role))
		if err != nil {
			t.Fatal(err)
		}
		return User{ID: id, Username: name, Role: role}
	}
	rec := &fakeRecorder{}
	return accountsTest{
		st: st, users: NewUsers(st).WithAudit(rec), rec: rec,
		owner: add("owner", RoleAdmiral), captain: add("cap", RoleCaptain), crew: add("deckhand", RoleCrew),
	}
}

// ctx is a request logged in as u.
func (a accountsTest) ctx(u User) context.Context { return WithUser(context.Background(), u) }

// canLogin reports whether username can log in with password.
func (a accountsTest) canLogin(t *testing.T, username, password string) bool {
	t.Helper()
	_, _, err := NewAuth(a.st).Login(context.Background(), username, password, "")
	return err == nil
}

var passphrasePattern = regexp.MustCompile(`^[a-z2-9]{4}-[a-z2-9]{4}-[a-z2-9]{4}-[a-z2-9]{4}$`)

func TestCreateAccount(t *testing.T) {
	a := newAccountsTest(t)

	acc, err := a.users.Create(a.ctx(a.captain), " bob ", RoleCrew)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if acc.User.Username != "bob" || acc.User.Role != RoleCrew || acc.User.ID == 0 || acc.User.CreatedAt.IsZero() {
		t.Errorf("user = %+v", acc.User)
	}
	if !passphrasePattern.MatchString(acc.Passphrase) {
		t.Errorf("passphrase %q doesn't look like xxxx-xxxx-xxxx-xxxx", acc.Passphrase)
	}
	if !a.canLogin(t, "bob", acc.Passphrase) {
		t.Error("bob can't log in with the new passphrase")
	}
	if got := a.rec.summary(); !slices.Equal(got, []string{"user.create bob role CREW"}) {
		t.Errorf("recorded %q", got)
	}

	tests := []struct {
		name    string
		as      User
		user    string
		role    Role
		wantErr error
	}{
		{"admiral can add a captain", a.owner, "carol", RoleCaptain, nil},
		{"captain can't add a captain", a.captain, "dave", RoleCaptain, ErrOutranked},
		{"nobody adds an admiral", a.owner, "eve", RoleAdmiral, ErrOutranked},
		{"crew can't add anyone", a.crew, "frank", RoleVisitor, ErrForbidden},
		{"bad username", a.owner, "a b", RoleVisitor, ErrInvalidUsername},
		{"unknown role", a.owner, "gina", "ROOT", ErrInvalidRole},
		{"name taken", a.owner, "bob", RoleVisitor, store.ErrUsernameTaken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := a.users.Create(a.ctx(tc.as), tc.user, tc.role); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestResetPassphrase(t *testing.T) {
	a := newAccountsTest(t)
	ctx := context.Background()

	// The crew member is logged in on a device.
	token, _, err := NewAuth(a.st).Login(ctx, "deckhand", goodPassword, "")
	if err != nil {
		t.Fatal(err)
	}

	acc, err := a.users.ResetPassphrase(a.ctx(a.captain), a.crew.ID)
	if err != nil {
		t.Fatalf("ResetPassphrase: %v", err)
	}
	if a.canLogin(t, "deckhand", goodPassword) || !a.canLogin(t, "deckhand", acc.Passphrase) {
		t.Error("old passphrase still works, or the new one doesn't")
	}
	if _, err := NewAuth(a.st).Authenticate(ctx, token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("old session still works: err = %v", err)
	}
	if got := a.rec.summary(); !slices.Equal(got, []string{"user.passphrase_reset deckhand"}) {
		t.Errorf("recorded %q", got)
	}

	for _, tc := range []struct {
		name    string
		as      User
		id      int64
		wantErr error
	}{
		{"captain can't reset themselves", a.captain, a.captain.ID, ErrSelf},
		{"captain can't reset the admiral", a.captain, a.owner.ID, ErrAdmiralAccount},
		{"admiral can't reset themselves here", a.owner, a.owner.ID, ErrSelf},
		{"crew can't reset", a.crew, a.crew.ID, ErrForbidden},
		{"unknown user", a.owner, 999, store.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := a.users.ResetPassphrase(a.ctx(tc.as), tc.id); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestDeleteAccount(t *testing.T) {
	a := newAccountsTest(t)

	// A second captain, so we can check captains can't delete each other.
	other, err := a.users.Create(a.ctx(a.owner), "cap2", RoleCaptain)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.users.Delete(a.ctx(a.captain), other.User.ID); !errors.Is(err, ErrOutranked) {
		t.Fatalf("captain deleting a captain: err = %v, want ErrOutranked", err)
	}
	if err := a.users.Delete(a.ctx(a.captain), a.owner.ID); !errors.Is(err, ErrAdmiralAccount) {
		t.Fatalf("deleting the admiral: err = %v, want ErrAdmiralAccount", err)
	}

	a.rec.entries = nil
	if err := a.users.Delete(a.ctx(a.captain), a.crew.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := a.st.GetUser(context.Background(), a.crew.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("user still there: err = %v", err)
	}
	if got := a.rec.summary(); !slices.Equal(got, []string{"user.delete deckhand was CREW"}) {
		t.Errorf("recorded %q", got)
	}
}

func TestChangePassphrase(t *testing.T) {
	a := newAccountsTest(t)
	ctx := a.ctx(a.crew)
	const next = "a much longer new passphrase"

	if err := a.users.ChangePassphrase(ctx, "not my passphrase", next); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong current: err = %v", err)
	}
	if err := a.users.ChangePassphrase(ctx, goodPassword, "short"); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("short new: err = %v", err)
	}
	if err := a.users.ChangePassphrase(context.Background(), goodPassword, next); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("not logged in: err = %v", err)
	}

	token, _, _ := NewAuth(a.st).Login(context.Background(), "deckhand", goodPassword, "")
	if err := a.users.ChangePassphrase(ctx, goodPassword, next); err != nil {
		t.Fatalf("ChangePassphrase: %v", err)
	}
	if a.canLogin(t, "deckhand", goodPassword) || !a.canLogin(t, "deckhand", next) {
		t.Error("old passphrase still works, or the new one doesn't")
	}
	if _, err := NewAuth(a.st).Authenticate(context.Background(), token); !errors.Is(err, ErrUnauthenticated) {
		t.Error("sessions from before the change still work")
	}
}

func TestSetRoleRespectsRank(t *testing.T) {
	a := newAccountsTest(t)
	other, _ := a.users.Create(a.ctx(a.owner), "cap2", RoleCaptain)

	for _, tc := range []struct {
		name    string
		as      User
		id      int64
		role    Role
		wantErr error
	}{
		{"captain promotes crew to operator", a.captain, a.crew.ID, RoleOperator, nil},
		{"captain can't promote to captain", a.captain, a.crew.ID, RoleCaptain, ErrOutranked},
		{"captain can't demote a captain", a.captain, other.User.ID, RoleVisitor, ErrOutranked},
		{"admiral demotes a captain", a.owner, other.User.ID, RoleCrew, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := a.users.SetRole(a.ctx(tc.as), tc.id, tc.role); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestOutranks(t *testing.T) {
	if !RoleAdmiral.Outranks(RoleCaptain) || !RoleCaptain.Outranks(RoleVisitor) {
		t.Error("higher roles must outrank lower ones")
	}
	if RoleCaptain.Outranks(RoleCaptain) || RoleCrew.Outranks(RoleOperator) || Role("ROOT").Outranks(RoleVisitor) {
		t.Error("equal, lower and unknown roles must not outrank")
	}
}
