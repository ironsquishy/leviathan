package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/service"
)

// uninstallSetup gives a test system plus a data folder with a database.
func uninstallSetup(t *testing.T) (system, *[]string, string) {
	t.Helper()
	sys, ran := testSystem(t, true)
	data := filepath.Join(t.TempDir(), "lib", "leviathan")
	if err := os.MkdirAll(data, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "leviathan.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sys.configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEVIATHAN_DATA_DIR", data)
	return sys, ran, data
}

func runUninstall(t *testing.T, sys system, purge purger, input string, args ...string) (string, error) {
	t.Helper()
	cmd := newUninstallCmd(sys, purge)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetIn(strings.NewReader(input))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestUninstallKeepsData(t *testing.T) {
	sys, ran, data := uninstallSetup(t)
	purged := false
	purge := func(context.Context, config.Config) (service.PurgeReport, error) {
		purged = true
		return service.PurgeReport{}, nil
	}

	out, err := runUninstall(t, sys, purge, "yes\n")
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}

	exe, _ := sys.exe()
	if exists(exe) || exists(sys.unitPath) {
		t.Error("binary or unit still there")
	}
	if !exists(data) || !exists(sys.configDir) || purged {
		t.Error("data, config or game servers were removed without --purge")
	}
	want := []string{"systemctl stop leviathan", "systemctl disable leviathan", "systemctl daemon-reload"}
	if !slices.Equal(*ran, want) {
		t.Errorf("ran %q, want %q", *ran, want)
	}
	if !strings.Contains(out, "add --purge") {
		t.Errorf("output doesn't say what was kept: %q", out)
	}
}

func TestUninstallPurge(t *testing.T) {
	sys, ran, data := uninstallSetup(t)
	purge := func(context.Context, config.Config) (service.PurgeReport, error) {
		return service.PurgeReport{Containers: 2, Volumes: 3}, nil
	}

	out, err := runUninstall(t, sys, purge, "", "--purge", "--yes")
	if err != nil {
		t.Fatalf("uninstall --purge: %v", err)
	}
	if exists(data) || exists(sys.configDir) {
		t.Error("data or config still there")
	}
	if !slices.Contains(*ran, "userdel leviathan") {
		t.Errorf("leviathan user not removed: ran %q", *ran)
	}
	if !strings.Contains(out, "2 game containers and 3 save volumes") {
		t.Errorf("output = %q", out)
	}
}

func TestUninstallStopsSafely(t *testing.T) {
	noPurge := func(context.Context, config.Config) (service.PurgeReport, error) { return service.PurgeReport{}, nil }

	// Anything but "yes" cancels, and nothing changes.
	sys, ran, _ := uninstallSetup(t)
	if _, err := runUninstall(t, sys, noPurge, "no\n"); err == nil || len(*ran) != 0 || !exists(sys.unitPath) {
		t.Fatalf("cancel: err %v, ran %q", err, *ran)
	}

	// If Docker cleanup fails, files stay so you can fix it and retry.
	sys, _, data := uninstallSetup(t)
	failing := func(context.Context, config.Config) (service.PurgeReport, error) {
		return service.PurgeReport{}, errors.New("docker isn't reachable")
	}
	if _, err := runUninstall(t, sys, failing, "", "--purge", "--yes"); err == nil || !exists(data) || !exists(sys.unitPath) {
		t.Fatalf("docker down: err %v, data kept %v", err, exists(data))
	}

	// Without root, nothing happens.
	sys, _, _ = uninstallSetup(t)
	sys.euid = func() int { return 1000 }
	if _, err := runUninstall(t, sys, noPurge, "", "--yes"); err == nil || !exists(sys.unitPath) {
		t.Fatalf("no root: err = %v", err)
	}
}

func TestSafeToDelete(t *testing.T) {
	notOurs := t.TempDir() // exists, but has no leviathan.db
	for _, dir := range []string{"/", "/var", "data", "./data", notOurs} {
		if err := safeToDelete(dir); err == nil {
			t.Errorf("safeToDelete(%q) = nil, want a refusal", dir)
		}
	}
	if err := safeToDelete(filepath.Join(t.TempDir(), "gone")); err != nil {
		t.Errorf("missing folder: %v", err)
	}
}
