package service

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/store"
)

// fakeRecorder keeps entries in memory, for checking what services record.
type fakeRecorder struct{ entries []Entry }

func (f *fakeRecorder) Record(_ context.Context, e Entry) { f.entries = append(f.entries, e) }

// summary is "action target detail" per entry, easy to compare.
func (f *fakeRecorder) summary() []string {
	var out []string
	for _, e := range f.entries {
		out = append(out, strings.Join(strings.Fields(string(e.Action)+" "+e.Target+" "+e.Detail), " "))
	}
	return out
}

func newTestAudit(t *testing.T) (*Audit, *store.Store, *time.Time) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	a := NewAudit(st)
	a.now = func() time.Time { return now }
	return a, st, &now
}

func TestAuditRecordAndList(t *testing.T) {
	a, st, now := newTestAudit(t)
	bob, err := st.CreateUser(context.Background(), "bob", "hash", string(RoleCrew))
	if err != nil {
		t.Fatal(err)
	}

	// A logged-in user, from a request with an IP.
	ctx := WithClientIP(WithUser(context.Background(), User{ID: bob, Username: "bob", Role: RoleCrew}), "203.0.113.7")
	a.Record(ctx, Entry{Action: ActionServerStart, Target: "mc"})

	// A login attempt: nobody is logged in yet, so the entry names them.
	a.Record(WithClientIP(context.Background(), "198.51.100.1"), Entry{Action: ActionLoginFailed, Actor: "mallory"})

	// A CLI command: no user, no IP.
	*now = now.Add(time.Minute)
	a.Record(context.Background(), Entry{Action: ActionUserRole, Target: "bob", Detail: "VISITOR → CREW"})

	events, err := a.List(as(RoleCaptain), AuditFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	want := []AuditEvent{
		{ID: 3, At: now.UTC(), Actor: "cli", Action: ActionUserRole, Target: "bob", Detail: "VISITOR → CREW"},
		{ID: 2, At: now.Add(-time.Minute), Actor: "mallory", Action: ActionLoginFailed, IP: "198.51.100.1"},
		{ID: 1, At: now.Add(-time.Minute), Actor: "bob", Action: ActionServerStart, Target: "mc", IP: "203.0.113.7"},
	}
	if !slices.Equal(events, want) {
		t.Fatalf("events =\n%+v\nwant\n%+v", events, want)
	}

	// Filters pass through.
	events, _ = a.List(as(RoleAdmiral), AuditFilter{Action: ActionLoginFailed})
	if len(events) != 1 || events[0].Actor != "mallory" {
		t.Errorf("filtered = %+v", events)
	}

	// Only Admiral and Captain may read it.
	for _, role := range []Role{RoleOperator, RoleCrew, RoleVisitor} {
		if _, err := a.List(as(role), AuditFilter{}); !errors.Is(err, ErrForbidden) {
			t.Errorf("%s: err = %v, want ErrForbidden", role, err)
		}
	}
}

func TestAuditLimitAndPrune(t *testing.T) {
	a, _, now := newTestAudit(t)
	ctx := context.Background()

	// 250 events, a day apart, ending today.
	*now = now.AddDate(0, 0, -249)
	for range 250 {
		a.Record(ctx, Entry{Action: ActionLogin, Actor: "bob"})
		*now = now.AddDate(0, 0, 1)
	}
	*now = now.AddDate(0, 0, -1) // back to today

	for _, tc := range []struct{ limit, want int }{{0, 50}, {10, 10}, {1000, 200}} {
		events, err := a.List(as(RoleAdmiral), AuditFilter{Limit: tc.limit})
		if err != nil || len(events) != tc.want {
			t.Errorf("limit %d: got %d events, %v; want %d", tc.limit, len(events), err, tc.want)
		}
	}

	// Kept: the last 90 days (today and 89 before), plus the one exactly
	// 90 days old, since only older ones go.
	n, err := a.Prune(ctx)
	if err != nil || n != 250-91 {
		t.Fatalf("Prune = %d, %v; want %d", n, err, 250-91)
	}
}

func TestServersRecordActions(t *testing.T) {
	_, cd, st := newCreateTest(t)
	d := &consoleDocker{createDocker: cd}
	rec := &fakeRecorder{}
	svc := NewServers(st, d).WithModsRoot(t.TempDir()).WithAudit(rec)
	ctx := loggedIn()

	steps := []func() error{
		func() error {
			_, err := svc.Create(ctx, CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()})
			return err
		},
		func() error { _, err := svc.Start(ctx, 1); return err },
		func() error { _, err := svc.SendCommand(ctx, 1, "say hi"); return err },
		func() error {
			_, err := svc.UpdateSettings(ctx, 1, map[string]string{"difficulty": "hard", "motd": "Welcome"})
			return err
		},
		func() error { _, err := svc.UploadMod(ctx, 1, "sodium.jar", strings.NewReader("jar")); return err },
		func() error { return svc.DeleteMod(ctx, 1, "sodium.jar") },
		func() error { _, err := svc.Stop(ctx, 1); return err },
		func() error { return svc.Delete(ctx, 1, true) },
	}
	for i, step := range steps {
		if i == 2 {
			d.states["cid-leviathan-mc"] = "running" // the console needs a running server
		}
		if err := step(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}

	want := []string{
		"server.create mc game minecraft",
		"server.start mc",
		"server.command mc say hi",
		"server.settings mc changed difficulty, motd",
		"mod.upload mc sodium.jar",
		"mod.delete mc sodium.jar",
		"server.stop mc",
		"server.delete mc saves and mods deleted",
	}
	if got := rec.summary(); !slices.Equal(got, want) {
		t.Fatalf("recorded\n%q\nwant\n%q", got, want)
	}

	// Refused actions aren't recorded.
	rec.entries = nil
	if _, err := svc.List(as(RoleVisitor)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Start(as(RoleVisitor), 1); !errors.Is(err, ErrForbidden) {
		t.Fatalf("visitor start: %v", err)
	}
	if len(rec.entries) != 0 {
		t.Fatalf("recorded %q for a refused action", rec.summary())
	}
}

func TestAuthAndUsersRecordActions(t *testing.T) {
	a, _ := newTestAuth(t)
	rec := &fakeRecorder{}
	a.WithAudit(rec)
	ctx := context.Background()

	if _, err := a.CreateUser(ctx, "alice", goodPassword, RoleVisitor); err != nil {
		t.Fatal(err)
	}
	_, _, _ = a.Login(ctx, "alice", "wrong passphrase!", "")
	_, _, _ = a.Login(ctx, "mallory", goodPassword, "")
	_, _, _ = a.Login(ctx, strings.Repeat("x", 100), goodPassword, "")
	token, alice, err := a.Login(ctx, "alice", goodPassword, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Logout(WithUser(ctx, alice), token); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"user.create alice role VISITOR",
		"auth.login_failed wrong passphrase",
		"auth.login_failed unknown username",
		"auth.login_failed unknown username",
		"auth.login",
		"auth.logout",
	}
	if got := rec.summary(); !slices.Equal(got, want) {
		t.Fatalf("recorded\n%q\nwant\n%q", got, want)
	}
	if e := rec.entries[1]; e.Actor != "alice" || e.ActorID != alice.ID {
		t.Errorf("wrong passphrase entry = %+v, want alice's id", e)
	}
	if e := rec.entries[2]; e.Actor != "mallory" || e.ActorID != 0 {
		t.Errorf("unknown user entry = %+v", e)
	}
	if got := rec.entries[3].Actor; len([]rune(got)) != 65 { // 64 + "…"
		t.Errorf("long username stored as %d runes", len([]rune(got)))
	}

	// Role changes.
	st := a.store.(*store.Store)
	users := NewUsers(st).WithAudit(rec)
	rec.entries = nil
	if _, err := users.SetRole(as(RoleCaptain), alice.ID, RoleCrew); err != nil {
		t.Fatal(err)
	}
	if got := rec.summary(); !slices.Equal(got, []string{"user.role alice VISITOR → CREW"}) {
		t.Fatalf("recorded %q", got)
	}
}
