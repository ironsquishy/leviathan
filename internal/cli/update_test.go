package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/ironsquishy/leviathan/internal/selfupdate"
)

// fakeReleases always offers v9.0.0.
type fakeReleases struct{}

func (fakeReleases) Latest(context.Context) (string, error) { return "v9.0.0", nil }
func (fakeReleases) Download(_ context.Context, v string) (selfupdate.Release, error) {
	return selfupdate.Release{Version: v, Binary: []byte("new binary"), Unit: []byte("[Unit] new")}, nil
}

// testSystem is a Linux machine in a temp folder: the binary and unit are
// real files there, and commands are recorded instead of run.
func testSystem(t *testing.T, root bool) (system, *[]string) {
	t.Helper()
	dir := t.TempDir()
	exe := filepath.Join(dir, "leviathan")
	unit := filepath.Join(dir, "leviathan.service")
	for path, body := range map[string]string{exe: "old binary", unit: "[Unit] old"} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var ran []string
	euid := 1000
	if root {
		euid = 0
	}
	return system{
		goos: "linux",
		euid: func() int { return euid },
		exe:  func() (string, error) { return exe, nil },
		run: func(name string, args ...string) error {
			ran = append(ran, name+" "+strings.Join(args, " "))
			return nil
		},
		unitPath:  unit,
		configDir: filepath.Join(dir, "etc"),
	}, &ran
}

func TestUpdate(t *testing.T) {
	sys, ran := testSystem(t, true)
	cmd := newUpdateCmd(sys, fakeReleases{})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("update: %v", err)
	}

	exe, _ := sys.exe()
	if b, _ := os.ReadFile(exe); string(b) != "new binary" {
		t.Errorf("binary = %q", b)
	}
	if b, _ := os.ReadFile(sys.unitPath); string(b) != "[Unit] new" {
		t.Errorf("unit = %q", b)
	}
	want := []string{"systemctl daemon-reload", "systemctl is-active --quiet leviathan", "systemctl restart leviathan"}
	if !slices.Equal(*ran, want) {
		t.Errorf("ran %q, want %q", *ran, want)
	}
	if !strings.Contains(out.String(), "→ v9.0.0") {
		t.Errorf("output = %q", out.String())
	}
}

func TestUpdateCheckAndRules(t *testing.T) {
	// --check only reports, and needs no root.
	sys, ran := testSystem(t, false)
	cmd := newUpdateCmd(sys, fakeReleases{})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--check"})
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "Update available") || len(*ran) != 0 {
		t.Fatalf("--check: err %v, output %q, ran %q", err, out.String(), *ran)
	}

	// Updating without root is refused before anything changes.
	cmd = newUpdateCmd(sys, fakeReleases{})
	cmd.SetOut(&out)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "sudo") {
		t.Fatalf("no root: err = %v", err)
	}

	// Already on the latest version: nothing to do.
	old := buildinfo.Version
	buildinfo.Version = "v9.0.0"
	t.Cleanup(func() { buildinfo.Version = old })
	out.Reset()
	cmd = newUpdateCmd(sys, fakeReleases{})
	cmd.SetOut(&out)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), "already up to date") {
		t.Fatalf("up to date: err %v, output %q", err, out.String())
	}
}
