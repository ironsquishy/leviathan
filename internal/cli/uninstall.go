package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
	"github.com/spf13/cobra"
)

// purger removes every game server from Docker (service.Servers.Purge).
type purger func(ctx context.Context, cfg config.Config) (service.PurgeReport, error)

func newUninstallCmd(sys system, purge purger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove Leviathan from this machine",
		Long: "Stop the service and remove the program and its systemd unit.\n" +
			"Your data, config and game servers are kept unless you add --purge.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			purgeAll, _ := cmd.Flags().GetBool("purge")
			yes, _ := cmd.Flags().GetBool("yes")

			if err := sys.requireRoot("uninstall"); err != nil {
				return err
			}
			cfgPath, _ := cmd.Flags().GetString("config")
			cfg, err := config.Load(cfgPath)
			if err != nil {
				return err
			}
			exe, err := sys.exe()
			if err != nil {
				return fmt.Errorf("find this binary: %w", err)
			}
			if purgeAll {
				if err := safeToDelete(cfg.DataDir); err != nil {
					return err
				}
			}

			// Say exactly what will happen, then ask.
			fmt.Fprintln(out, "This will remove:")
			fmt.Fprintf(out, "  the service and %s\n", sys.unitPath)
			fmt.Fprintf(out, "  the program %s\n", exe)
			if purgeAll {
				fmt.Fprintln(out, "  every game server, with its saves and mods")
				fmt.Fprintf(out, "  all data in %s (accounts, settings)\n", cfg.DataDir)
				fmt.Fprintf(out, "  the config in %s and the leviathan user\n", sys.configDir)
			} else {
				fmt.Fprintf(out, "Kept: data in %s, config, and game servers (add --purge to remove them).\n", cfg.DataDir)
			}
			if !yes && !confirm(cmd.InOrStdin(), out) {
				return errors.New("cancelled, nothing was removed")
			}

			// Stop first, so nothing recreates containers while we work.
			_ = sys.run("systemctl", "stop", serviceName) // fine if it isn't running

			if purgeAll {
				report, err := purge(cmd.Context(), cfg)
				if err != nil {
					return fmt.Errorf("remove game servers (nothing else was removed): %w", err)
				}
				fmt.Fprintf(out, "Removed %d game containers and %d save volumes.\n", report.Containers, report.Volumes)
			}

			_ = sys.run("systemctl", "disable", serviceName)
			if err := removeIfExists(sys.unitPath); err != nil {
				return err
			}
			_ = sys.run("systemctl", "daemon-reload")

			if purgeAll {
				if err := os.RemoveAll(cfg.DataDir); err != nil {
					return fmt.Errorf("remove %s: %w", cfg.DataDir, err)
				}
				if err := os.RemoveAll(sys.configDir); err != nil {
					return fmt.Errorf("remove %s: %w", sys.configDir, err)
				}
				_ = sys.run("userdel", "leviathan") // fine if it doesn't exist
			}

			// Last: Linux lets a running program delete its own file.
			if err := removeIfExists(exe); err != nil {
				return err
			}
			fmt.Fprintln(out, "Leviathan is uninstalled.")
			return nil
		},
	}

	cmd.Flags().Bool("purge", false, "also delete all game servers, saves, mods, accounts and config")
	cmd.Flags().Bool("yes", false, "don't ask for confirmation")
	return cmd
}

// confirm asks the user to type "yes".
func confirm(in io.Reader, out io.Writer) bool {
	fmt.Fprint(out, `Type "yes" to continue: `)
	line, _ := bufio.NewReader(in).ReadString('\n')
	return strings.TrimSpace(line) == "yes"
}

// safeToDelete guards --purge against a config mistake, like data_dir =
// "/". It must be an absolute path at least two folders deep, and hold a
// Leviathan database (or not exist at all).
func safeToDelete(dir string) error {
	clean := filepath.Clean(dir)
	if !filepath.IsAbs(clean) || strings.Count(clean, string(filepath.Separator)) < 2 {
		return fmt.Errorf("refusing to delete data_dir %q: use an absolute path like /var/lib/leviathan", dir)
	}
	if _, err := os.Stat(clean); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if _, err := os.Stat(filepath.Join(clean, "leviathan.db")); err != nil {
		return fmt.Errorf("refusing to delete %s: it has no leviathan.db, so it may not be Leviathan's folder", clean)
	}
	return nil
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}

// purgeDocker is the real purger: it opens the database and Docker.
func purgeDocker(ctx context.Context, cfg config.Config) (service.PurgeReport, error) {
	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return service.PurgeReport{}, err
	}
	defer db.Close()

	dk, err := docker.New()
	if err != nil {
		return service.PurgeReport{}, err
	}
	defer dk.Close()
	if err := dk.PingContext(ctx); err != nil {
		return service.PurgeReport{}, fmt.Errorf("docker isn't reachable: %w", err)
	}

	modsDir, err := cfg.ModsDir()
	if err != nil {
		return service.PurgeReport{}, err
	}
	return service.NewServers(db, dk).WithModsRoot(modsDir).Purge(ctx)
}
