package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ironsquishy/leviathan/internal/store"
)

// Stubs so fakeStore (users_test.go) still satisfies userStore.
func (fakeStore) GetUser(context.Context, int64) (store.User, error) { return store.User{}, errNotUsed }
func (fakeStore) SetUserRole(context.Context, int64, string) error   { return errNotUsed }
func (fakeStore) CountUsersWithRole(context.Context, string) (int, error) {
	return 0, errNotUsed
}

func (fakeStore) CreateUser(context.Context, string, string, string) (int64, error) {
	return 0, errNotUsed
}
func (fakeStore) UserCredentials(context.Context, string) (store.User, string, error) {
	return store.User{}, "", errNotUsed
}
func (fakeStore) SetPasswordHash(context.Context, int64, string) error     { return errNotUsed }
func (fakeStore) DeleteUser(context.Context, int64) error                  { return errNotUsed }
func (fakeStore) DeleteUserSessions(context.Context, int64) (int64, error) { return 0, errNotUsed }

// as returns a context logged in as a user with role.
func as(role Role) context.Context {
	return WithUser(context.Background(), User{ID: 1, Username: "someone", Role: role})
}

func TestRoles(t *testing.T) {
	if !RoleCaptain.Can(PermUsersManage) || !RoleOperator.Can(PermServerConsole) || !RoleCrew.Can(PermServerControl) {
		t.Error("captain manages users, operator uses the console, crew starts and stops")
	}
	if RoleCrew.Can(PermServerConsole) || RoleVisitor.Can(PermServerControl) || RoleOperator.Can(PermServerDelete) {
		t.Error("crew has no console, visitors can't start, operators can't delete")
	}
	if Role("ROOT").Valid() || Role("ROOT").Can(PermServerView) {
		t.Error("unknown roles must be invalid and allow nothing")
	}

	// Permissions returns a copy: changing it must not change the role.
	perms := RoleVisitor.Permissions()
	perms[0] = PermUsersManage
	if RoleVisitor.Can(PermUsersManage) {
		t.Fatal("editing Permissions() changed the role")
	}
}

// TestServerPermissions runs each server action as each role.
func TestServerPermissions(t *testing.T) {
	everyone := Roles()
	tests := []struct {
		action string
		run    func(ctx context.Context, svc *Servers) error
		allow  []Role
	}{
		{"list", func(ctx context.Context, svc *Servers) error { _, err := svc.List(ctx); return err }, everyone},
		{"logs", func(ctx context.Context, svc *Servers) error { _, err := svc.Logs(ctx, 1, 0); return err }, everyone},
		{"stats", func(ctx context.Context, svc *Servers) error { _, err := svc.Stats(ctx, 1); return err }, everyone},
		{"start", func(ctx context.Context, svc *Servers) error { _, err := svc.Start(ctx, 1); return err }, []Role{RoleAdmiral, RoleCaptain, RoleOperator, RoleCrew}},
		{"command", func(ctx context.Context, svc *Servers) error { _, err := svc.SendCommand(ctx, 1, "list"); return err }, []Role{RoleAdmiral, RoleCaptain, RoleOperator}},
		{"create", func(ctx context.Context, svc *Servers) error {
			_, err := svc.Create(ctx, CreateInput{Name: "new", Game: "zomboid", Settings: map[string]string{"admin_password": "changeme1"}})
			return err
		}, []Role{RoleAdmiral}},
		{"settings", func(ctx context.Context, svc *Servers) error {
			_, err := svc.UpdateSettings(ctx, 1, map[string]string{"difficulty": "hard"})
			return err
		}, []Role{RoleAdmiral, RoleCaptain}},
		{"limits", func(ctx context.Context, svc *Servers) error {
			_, err := svc.UpdateLimits(ctx, 1, store.Limits{CPUCores: 2})
			return err
		}, []Role{RoleAdmiral, RoleCaptain}},
		{"delete", func(ctx context.Context, svc *Servers) error { return svc.Delete(ctx, 1, false) }, []Role{RoleAdmiral}},
	}

	for _, tc := range tests {
		for _, role := range Roles() {
			t.Run(tc.action+"/"+string(role), func(t *testing.T) {
				svc, d := newConsoleTest(t) // a Minecraft server with id 1
				d.states["cid-leviathan-mc"] = "running"

				err := tc.run(as(role), svc)
				allowed := false
				for _, r := range tc.allow {
					allowed = allowed || r == role
				}
				if allowed && err != nil {
					t.Fatalf("%s should be allowed, got %v", role, err)
				}
				if !allowed && !errors.Is(err, ErrForbidden) {
					t.Fatalf("%s should be forbidden, got %v", role, err)
				}
			})
		}
	}
}

func TestSetRole(t *testing.T) {
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()

	owner, _ := st.CreateUser(ctx, "owner", "hash", string(RoleAdmiral))
	bob, _ := st.CreateUser(ctx, "bob", "hash", string(RoleVisitor))
	users := NewUsers(st)

	got, err := users.SetRole(as(RoleCaptain), bob, RoleCrew)
	if err != nil || got.Role != RoleCrew || got.Username != "bob" {
		t.Fatalf("SetRole = %+v, %v; want bob as CREW", got, err)
	}

	tests := []struct {
		name    string
		ctx     context.Context
		id      int64
		role    Role
		wantErr error
	}{
		{name: "operator can't change roles", ctx: as(RoleOperator), id: bob, role: RoleCaptain, wantErr: ErrForbidden},
		{name: "unknown role", ctx: as(RoleCaptain), id: bob, role: "ROOT", wantErr: ErrInvalidRole},
		{name: "unknown user", ctx: as(RoleCaptain), id: 999, role: RoleCrew, wantErr: store.ErrNotFound},
		{name: "can't make a second Admiral", ctx: as(RoleAdmiral), id: bob, role: RoleAdmiral, wantErr: ErrAdmiralRole},
		{name: "can't demote the Admiral", ctx: as(RoleCaptain), id: owner, role: RoleVisitor, wantErr: ErrAdmiralRole},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := users.SetRole(tc.ctx, tc.id, tc.role); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestUsersListNeedsPermission(t *testing.T) {
	if _, err := NewUsers(fakeStore{}).List(as(RoleCrew)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("crew listing users: err = %v, want ErrForbidden", err)
	}
}
