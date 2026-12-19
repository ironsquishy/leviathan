package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/mods"
)

// newModsTest gives a Minecraft server (id 1), a Zomboid server (id 2)
// and the mods root folder.
func newModsTest(t *testing.T) (*Servers, *createDocker, string) {
	t.Helper()
	svc, d, _ := newCreateTest(t)
	root := t.TempDir()
	svc.WithModsRoot(root)

	if _, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "pz", Game: "zomboid", Settings: map[string]string{"admin_password": "changeme1"}}); err != nil {
		t.Fatal(err)
	}
	return svc, d, root
}

func TestModsMountedIntoContainer(t *testing.T) {
	_, d, root := newModsTest(t)

	mc, pz := d.specs[0], d.specs[1]
	if got := mc.Binds[filepath.Join(root, "mc")]; got != "/mods" {
		t.Errorf("minecraft binds = %v, want the mods folder on /mods", mc.Binds)
	}
	if len(pz.Binds) != 0 {
		t.Errorf("zomboid has no mods folder, got binds %v", pz.Binds)
	}
}

func TestUploadListDeleteMod(t *testing.T) {
	svc, _, root := newModsTest(t)
	ctx := loggedIn()

	f, err := svc.UploadMod(ctx, 1, "sodium.jar", strings.NewReader("jar"))
	if err != nil {
		t.Fatalf("UploadMod: %v", err)
	}
	if f.Name != "sodium.jar" || f.Size != 3 {
		t.Errorf("got %+v", f)
	}
	if _, err := os.Stat(filepath.Join(root, "mc", "sodium.jar")); err != nil {
		t.Fatalf("file not in the server's mods folder: %v", err)
	}

	files, err := svc.Mods(ctx, 1)
	if err != nil || len(files) != 1 || files[0].Name != "sodium.jar" {
		t.Fatalf("Mods = %+v, %v", files, err)
	}

	if err := svc.DeleteMod(ctx, 1, "sodium.jar"); err != nil {
		t.Fatalf("DeleteMod: %v", err)
	}
	if err := svc.DeleteMod(ctx, 1, "sodium.jar"); !errors.Is(err, mods.ErrNotFound) {
		t.Fatalf("second DeleteMod: err = %v, want mods.ErrNotFound", err)
	}
}

func TestModsErrors(t *testing.T) {
	svc, _, _ := newModsTest(t)
	upload := func(ctx context.Context, id int64, name string) error {
		_, err := svc.UploadMod(ctx, id, name, strings.NewReader("x"))
		return err
	}

	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"operator can't upload", upload(as(RoleOperator), 1, "a.jar"), ErrForbidden},
		{"operator can't delete", svc.DeleteMod(as(RoleOperator), 1, "a.jar"), ErrForbidden},
		{"unknown server", upload(loggedIn(), 99, "a.jar"), ErrServerNotFound},
		{"game without mods", upload(loggedIn(), 2, "a.jar"), ErrNoMods},
		{"path in the name", upload(loggedIn(), 1, "../a.jar"), mods.ErrInvalidName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(tc.err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", tc.err, tc.wantErr)
			}
		})
	}

	// Anyone who can see servers can see the list.
	if _, err := svc.Mods(as(RoleVisitor), 1); err != nil {
		t.Fatalf("visitor Mods: %v", err)
	}
}

func TestDeleteDataRemovesMods(t *testing.T) {
	svc, _, root := newModsTest(t)
	if _, err := svc.UploadMod(loggedIn(), 1, "sodium.jar", strings.NewReader("jar")); err != nil {
		t.Fatal(err)
	}

	if err := svc.Delete(loggedIn(), 1, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "mc")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("mods folder still there: err = %v", err)
	}
}
