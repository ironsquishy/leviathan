package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/ironsquishy/leviathan/internal/store"
)

func TestSync(t *testing.T) {
	svc, d, st := newCreateTest(t)
	ctx := context.Background()

	mc, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "vh", Game: "valheim", Settings: map[string]string{"password": "hunter22"}}); err != nil {
		t.Fatal(err)
	}
	// A server whose game template no longer exists can't be recreated.
	if _, err := st.CreateServer(ctx, store.Server{Name: "old", Game: "tetris"}); err != nil {
		t.Fatal(err)
	}

	// Someone ran `docker rm leviathan-mc`, and a stray container exists.
	delete(d.states, "cid-leviathan-mc")
	d.states["stray"] = "exited"
	d.specs = nil

	report, err := svc.Sync(ctx)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if !slices.Equal(report.Recreated, []string{"mc"}) {
		t.Errorf("Recreated = %v, want [mc]", report.Recreated)
	}
	if !slices.Equal(report.Orphans, []string{"stray"}) {
		t.Errorf("Orphans = %v, want [stray]", report.Orphans)
	}
	if len(report.Failed) != 1 {
		t.Errorf("Failed = %v, want one error for old", report.Failed)
	}

	// The new container reuses the old volume, so the saves come back.
	if len(d.specs) != 1 || d.specs[0].Volumes["leviathan-mc-0"] != "/data" {
		t.Errorf("specs = %+v, want one for mc with volume leviathan-mc-0", d.specs)
	}
	row, err := st.GetServer(ctx, mc.ID)
	if err != nil || row.ContainerID != "cid-leviathan-mc" {
		t.Errorf("container ID = %q, %v; want cid-leviathan-mc", row.ContainerID, err)
	}

	// A second run has nothing left to fix.
	d.specs = nil
	report, err = svc.Sync(ctx)
	if err != nil || len(report.Recreated) != 0 || len(d.specs) != 0 {
		t.Errorf("second Sync: recreated %v, specs %d, err %v", report.Recreated, len(d.specs), err)
	}
}

func TestSyncDockerDown(t *testing.T) {
	svc, d, _ := newCreateTest(t)
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatal(err)
	}

	d.err = errors.New("cannot connect to docker")
	if _, err := svc.Sync(context.Background()); err == nil {
		t.Fatal("want an error when Docker is down")
	}
}
