package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// Stub so fakeServerStore (servers_test.go) still satisfies serverStore.
func (fakeServerStore) ReplaceContainer(context.Context, int64, string, map[string]string, store.Limits) error {
	return errNotUsed
}

// flakyDocker fails the next failCreates container creations.
type flakyDocker struct {
	*consoleDocker
	failCreates int
}

func (d *flakyDocker) CreateContainer(ctx context.Context, spec docker.ContainerSpec) (string, error) {
	if d.failCreates > 0 {
		d.failCreates--
		return "", errors.New("pull failed")
	}
	return d.consoleDocker.CreateContainer(ctx, spec)
}

// newSettingsTest gives a running Minecraft server (id 1) and a stopped
// Valheim server (id 2) with password "hunter22".
func newSettingsTest(t *testing.T) (*Servers, *flakyDocker, *store.Store) {
	t.Helper()
	_, cd, st := newCreateTest(t)
	d := &flakyDocker{consoleDocker: &consoleDocker{createDocker: cd}}
	svc := NewServers(st, d)

	if _, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "vh", Game: "valheim", Settings: map[string]string{"password": "hunter22"}}); err != nil {
		t.Fatal(err)
	}
	d.states["cid-leviathan-mc"] = "running"
	d.specs = nil
	return svc, d, st
}

func TestUpdateSettings(t *testing.T) {
	svc, d, st := newSettingsTest(t)

	got, err := svc.UpdateSettings(loggedIn(), 1, map[string]string{"difficulty": "hard"})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	// Stopped first so the game saves, then removed, recreated and started.
	if !slices.Equal(d.stopped, []string{"cid-leviathan-mc"}) || !slices.Equal(d.removed, []string{"cid-leviathan-mc"}) {
		t.Errorf("stopped %v, removed %v", d.stopped, d.removed)
	}
	if len(d.specs) != 1 || !slices.Contains(d.specs[0].Env, "DIFFICULTY=hard") {
		t.Fatalf("specs = %+v, want one with DIFFICULTY=hard", d.specs)
	}
	if d.specs[0].Volumes["leviathan-mc-0"] != "/data" {
		t.Errorf("new container must reuse the save volume, got %v", d.specs[0].Volumes)
	}
	if got.Status != StatusRunning || got.Settings["difficulty"] != "hard" || got.Settings["max_players"] != "10" {
		t.Errorf("got %s with settings %v", got.Status, got.Settings)
	}
	if row, _ := st.GetServer(context.Background(), 1); row.Settings["difficulty"] != "hard" {
		t.Errorf("saved settings = %v", row.Settings)
	}
}

func TestUpdateSettingsKeepsSecrets(t *testing.T) {
	svc, d, st := newSettingsTest(t)

	// The form sends the hidden password back empty: keep it.
	if _, err := svc.UpdateSettings(loggedIn(), 2, map[string]string{"password": "", "world_name": "Midgard"}); err != nil {
		t.Fatal(err)
	}
	row, _ := st.GetServer(context.Background(), 2)
	if row.Settings["password"] != "hunter22" || row.Settings["world_name"] != "Midgard" {
		t.Fatalf("settings = %v, want old password and new world", row.Settings)
	}
	if len(d.started) != 0 {
		t.Errorf("a stopped server was started: %v", d.started)
	}

	// A new value replaces it.
	if _, err := svc.UpdateSettings(loggedIn(), 2, map[string]string{"password": "odin-rules"}); err != nil {
		t.Fatal(err)
	}
	row, _ = st.GetServer(context.Background(), 2)
	if row.Settings["password"] != "odin-rules" {
		t.Fatalf("password = %q, want odin-rules", row.Settings["password"])
	}
}

func TestUpdateSettingsErrors(t *testing.T) {
	svc, d, _ := newSettingsTest(t)

	tests := []struct {
		name    string
		ctx     context.Context
		id      int64
		changes map[string]string
		wantErr error
	}{
		{name: "operator can't", ctx: as(RoleOperator), id: 1, changes: map[string]string{"difficulty": "hard"}, wantErr: ErrForbidden},
		{name: "unknown server", ctx: loggedIn(), id: 99, changes: map[string]string{"difficulty": "hard"}, wantErr: ErrServerNotFound},
		{name: "bad value", ctx: loggedIn(), id: 1, changes: map[string]string{"difficulty": "nightmare"}, wantErr: games.ErrInvalidSetting},
		{name: "unknown setting", ctx: loggedIn(), id: 1, changes: map[string]string{"cheats": "on"}, wantErr: games.ErrInvalidSetting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.UpdateSettings(tc.ctx, tc.id, tc.changes); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}

	// Unchanged settings leave the container alone.
	if _, err := svc.UpdateSettings(loggedIn(), 1, map[string]string{"difficulty": "normal"}); err != nil {
		t.Fatal(err)
	}
	if len(d.specs) != 0 || len(d.removed) != 0 {
		t.Fatalf("Docker was touched: specs %d, removed %v", len(d.specs), d.removed)
	}
}

func TestUpdateSettingsRestoresOnFailure(t *testing.T) {
	svc, d, st := newSettingsTest(t)
	d.failCreates = 1 // the new container fails; the restore succeeds

	if _, err := svc.UpdateSettings(loggedIn(), 1, map[string]string{"difficulty": "hard"}); err == nil {
		t.Fatal("want an error")
	}

	// The old settings came back, running as before.
	if len(d.specs) != 1 || !slices.Contains(d.specs[0].Env, "DIFFICULTY=normal") {
		t.Fatalf("specs = %+v, want the old settings recreated", d.specs)
	}
	if d.states["cid-leviathan-mc"] != "running" {
		t.Errorf("state = %q, want running again", d.states["cid-leviathan-mc"])
	}
	if row, _ := st.GetServer(context.Background(), 1); row.Settings["difficulty"] != "normal" {
		t.Errorf("saved settings = %v, want the old ones", row.Settings)
	}
}
