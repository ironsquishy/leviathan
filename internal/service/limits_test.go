package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/store"
)

// MachineSize makes every fake Docker a machine with 8 cores and 16 GB.
func (f *fakeDocker) MachineSize(context.Context) (int, int64, error) {
	return 8, 16384, f.err
}

func TestUpdateLimits(t *testing.T) {
	svc, d, st := newSettingsTest(t) // a running Minecraft server with id 1
	log := &fakeRecorder{}
	svc.WithAudit(log)
	limits := store.Limits{MemoryMB: 4096, CPUCores: 1.5}

	got, err := svc.UpdateLimits(loggedIn(), 1, limits)
	if err != nil {
		t.Fatalf("UpdateLimits: %v", err)
	}
	if got.Limits != limits || got.Status != StatusRunning {
		t.Errorf("got %s with limits %+v", got.Status, got.Limits)
	}

	// A new container with the limits and the old settings.
	if !slices.Equal(d.stopped, []string{"cid-leviathan-mc"}) || len(d.specs) != 1 {
		t.Fatalf("stopped %v, %d new containers; want one of each", d.stopped, len(d.specs))
	}
	if s := d.specs[0]; s.MemoryMB != 4096 || s.CPUCores != 1.5 || !slices.Contains(s.Env, "DIFFICULTY=normal") {
		t.Errorf("spec = %+v", s)
	}
	if len(log.entries) != 1 || log.entries[0].Detail != "memory 4096 MB, CPU 1.5 cores" {
		t.Errorf("audit log = %+v", log.entries)
	}

	// The same again changes nothing, so the game keeps running.
	if _, err := svc.UpdateLimits(loggedIn(), 1, limits); err != nil || len(d.specs) != 1 {
		t.Errorf("same limits: %v, %d containers made", err, len(d.specs))
	}

	// Other settings leave the limits alone, but must fit in them.
	if _, err := svc.UpdateSettings(loggedIn(), 1, map[string]string{"difficulty": "hard"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if s := d.specs[len(d.specs)-1]; s.MemoryMB != 4096 {
		t.Errorf("new settings lost the limit: %+v", s)
	}
	if _, err := svc.UpdateSettings(loggedIn(), 1, map[string]string{"memory": "4G"}); !errors.Is(err, ErrInvalidLimit) {
		t.Errorf("4G game in a 4 GB limit: err = %v, want ErrInvalidLimit", err)
	}

	// Zeros take the limits off again.
	if _, err := svc.UpdateLimits(loggedIn(), 1, store.Limits{}); err != nil {
		t.Fatalf("remove limits: %v", err)
	}
	if row, _ := st.GetServer(context.Background(), 1); row.Limits != (store.Limits{}) {
		t.Errorf("saved limits = %+v, want none", row.Limits)
	}
}

func TestUpdateLimitsErrors(t *testing.T) {
	svc, d, _ := newSettingsTest(t)

	tests := []struct {
		name   string
		limits store.Limits
		want   string
	}{
		{"too little memory", store.Limits{MemoryMB: 100}, "at least 256 MB"},
		{"negative memory", store.Limits{MemoryMB: -1}, "at least 256 MB"},
		{"too little CPU", store.Limits{CPUCores: 0.05}, "at least 0.1 cores"},
		{"less than the game needs", store.Limits{MemoryMB: 2048}, "at least 2560 MB"}, // memory setting 2G
		{"more memory than there is", store.Limits{MemoryMB: 20000}, "has 16384 MB"},
		{"more cores than there are", store.Limits{CPUCores: 9}, "has 8 CPU cores"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.UpdateLimits(loggedIn(), 1, tc.limits)
			if !errors.Is(err, ErrInvalidLimit) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want ErrInvalidLimit with %q", err, tc.want)
			}
		})
	}
	if _, err := svc.UpdateLimits(loggedIn(), 99, store.Limits{}); !errors.Is(err, ErrServerNotFound) {
		t.Errorf("unknown server: err = %v", err)
	}
	if len(d.stopped) != 0 || len(d.removed) != 0 {
		t.Errorf("a refused limit touched the server: stopped %v, removed %v", d.stopped, d.removed)
	}
}

func TestUpdateLimitsRestoresOnFailure(t *testing.T) {
	svc, d, st := newSettingsTest(t)
	d.failCreates = 1 // the new container fails; the restore succeeds

	if _, err := svc.UpdateLimits(loggedIn(), 1, store.Limits{CPUCores: 2}); err == nil {
		t.Fatal("want an error")
	}
	if len(d.specs) != 1 || d.specs[0].CPUCores != 0 || d.states["cid-leviathan-mc"] != "running" {
		t.Errorf("specs = %+v, state %q; want the old server back", d.specs, d.states["cid-leviathan-mc"])
	}
	if row, _ := st.GetServer(context.Background(), 1); row.Limits != (store.Limits{}) {
		t.Errorf("saved limits = %+v, want none", row.Limits)
	}
}

func TestCreateWithLimits(t *testing.T) {
	svc, d, _ := newCreateTest(t)
	in := CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA(), Limits: store.Limits{MemoryMB: 1024}}

	if _, err := svc.Create(loggedIn(), in); !errors.Is(err, ErrInvalidLimit) || len(d.specs) != 0 {
		t.Errorf("limit below the game's memory: err = %v, %d containers", err, len(d.specs))
	}

	in.Limits.MemoryMB = 3072
	got, err := svc.Create(loggedIn(), in)
	if err != nil || got.Limits.MemoryMB != 3072 || d.specs[0].MemoryMB != 3072 {
		t.Fatalf("Create = %+v, %v", got, err)
	}

	// Sync makes the lost container again, with its limits.
	delete(d.states, "cid-leviathan-mc")
	if _, err := svc.Sync(context.Background()); err != nil || len(d.specs) != 2 || d.specs[1].MemoryMB != 3072 {
		t.Errorf("Sync: %v, specs = %+v", err, d.specs)
	}
}

func TestParseMemoryMB(t *testing.T) {
	for in, want := range map[string]int64{"2G": 2048, "4096m": 4096, "1g": 1024, "": 0, "lots": 0, "G": 0, "1024": 0} {
		if got := parseMemoryMB(in); got != want {
			t.Errorf("parseMemoryMB(%q) = %d, want %d", in, got, want)
		}
	}
}
