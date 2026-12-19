package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/ironsquishy/leviathan/internal/selfupdate"
	"github.com/spf13/cobra"
)

// releases is what update needs from GitHub.
type releases interface {
	Latest(ctx context.Context) (string, error)
	Download(ctx context.Context, version string) (selfupdate.Release, error)
}

func newUpdateCmd(sys system, gh releases) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update Leviathan to the latest release",
		Long: "Download the latest release from GitHub, check its SHA-256, replace this\n" +
			"binary and restart the service. Config, accounts and game servers are kept.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			ctx := cmd.Context()
			check, _ := cmd.Flags().GetBool("check")
			force, _ := cmd.Flags().GetBool("force")
			target, _ := cmd.Flags().GetString("version")

			if target == "" {
				latest, err := gh.Latest(ctx)
				if err != nil {
					return err
				}
				target = latest
			}

			current := buildinfo.Version
			if check {
				if target == current {
					fmt.Fprintf(out, "Leviathan %s is up to date.\n", current)
				} else {
					fmt.Fprintf(out, "Update available: %s → %s. Run: sudo leviathan update\n", current, target)
				}
				return nil
			}
			if target == current && !force {
				fmt.Fprintf(out, "Leviathan %s is already up to date.\n", current)
				return nil
			}
			if err := sys.requireRoot("update"); err != nil {
				return err
			}

			fmt.Fprintf(out, "Downloading Leviathan %s...\n", target)
			rel, err := gh.Download(ctx, target)
			if err != nil {
				return err
			}

			exe, err := sys.exe()
			if err != nil {
				return fmt.Errorf("find this binary: %w", err)
			}
			if err := selfupdate.ReplaceFile(exe, rel.Binary, 0o755); err != nil {
				return fmt.Errorf("replace %s: %w", exe, err)
			}

			if err := updateUnit(sys, rel.Unit); err != nil {
				return err
			}

			if sys.serviceActive() {
				fmt.Fprintln(out, "Restarting the service...")
				if err := sys.run("systemctl", "restart", serviceName); err != nil {
					return fmt.Errorf("restart: %w", err)
				}
			}
			fmt.Fprintf(out, "Updated Leviathan %s → %s.\n", current, rel.Version)
			return nil
		},
	}

	cmd.Flags().Bool("check", false, "only say whether an update is available")
	cmd.Flags().String("version", "", "install this release instead of the latest, e.g. v0.1.0")
	cmd.Flags().Bool("force", false, "reinstall even if already on that version")
	return cmd
}

// updateUnit replaces the installed systemd unit if the release has a
// different one. Machines without the unit (not installed by install.sh)
// are left alone.
func updateUnit(sys system, unit []byte) error {
	old, err := os.ReadFile(sys.unitPath)
	if err != nil || len(unit) == 0 || bytes.Equal(old, unit) {
		return nil
	}
	if err := selfupdate.ReplaceFile(sys.unitPath, unit, 0o644); err != nil {
		return fmt.Errorf("update %s: %w", sys.unitPath, err)
	}
	return sys.run("systemctl", "daemon-reload")
}

// githubReleases is the real GitHub, for this machine's OS and CPU.
func githubReleases() releases {
	return selfupdate.New(releaseRepo, runtime.GOOS, runtime.GOARCH)
}
