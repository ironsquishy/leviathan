package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Paths the installer uses. update and uninstall change these.
const (
	systemUnitPath  = "/etc/systemd/system/leviathan.service"
	systemConfigDir = "/etc/leviathan"
	serviceName     = "leviathan"
	releaseRepo     = "ironsquishy/leviathan"
)

// system is everything update and uninstall need from the machine, in one
// place, so tests can run them against temporary folders and a fake
// systemctl instead of the real ones.
type system struct {
	goos      string
	euid      func() int
	exe       func() (string, error)                  // path of the running binary
	run       func(name string, args ...string) error // runs a command, e.g. systemctl
	unitPath  string
	configDir string
}

// realSystem is the machine Leviathan is running on.
func realSystem() system {
	return system{
		goos: runtime.GOOS,
		euid: os.Geteuid,
		exe: func() (string, error) {
			p, err := os.Executable()
			if err != nil {
				return "", err
			}
			return filepath.EvalSymlinks(p) // the real file, not a symlink to it
		},
		run: func(name string, args ...string) error {
			cmd := exec.Command(name, args...)
			cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
			return cmd.Run()
		},
		unitPath:  systemUnitPath,
		configDir: systemConfigDir,
	}
}

// requireRoot refuses to change an install without root on Linux.
func (s system) requireRoot(command string) error {
	if s.goos != "linux" {
		return errors.New(command + " works on Linux installs only (on other systems, rebuild from source)")
	}
	if s.euid() != 0 {
		return errors.New("needs root: run  sudo leviathan " + command)
	}
	return nil
}

// serviceActive reports whether the systemd service is running.
func (s system) serviceActive() bool {
	return s.run("systemctl", "is-active", "--quiet", serviceName) == nil
}
