package service

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPurge(t *testing.T) {
	svc, d, root := newModsTest(t) // minecraft "mc" and zomboid "pz"
	if _, err := svc.UploadMod(loggedIn(), 1, "sodium.jar", strings.NewReader("jar")); err != nil {
		t.Fatal(err)
	}
	d.states["stray"] = "exited" // a container with no server row
	d.removed, d.volumes = nil, nil

	report, err := svc.Purge(context.Background())
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}

	slices.Sort(d.removed)
	if want := []string{"cid-leviathan-mc", "cid-leviathan-pz", "stray"}; !slices.Equal(d.removed, want) {
		t.Errorf("removed containers %v, want %v", d.removed, want)
	}
	// Minecraft has 1 save volume, Zomboid 2.
	if want := []string{"leviathan-mc-0", "leviathan-pz-0", "leviathan-pz-1"}; !slices.Equal(d.volumes, want) {
		t.Errorf("removed volumes %v, want %v", d.volumes, want)
	}
	if report != (PurgeReport{Containers: 3, Volumes: 3}) {
		t.Errorf("report = %+v", report)
	}
	if _, err := os.Stat(filepath.Join(root, "mc")); !os.IsNotExist(err) {
		t.Errorf("mods folder still there: %v", err)
	}
}
