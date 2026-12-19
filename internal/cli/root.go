// Package cli defines Leviathan's command-line interface using cobra.
package cli

import (
	"github.com/ironsquishy/leviathan/internal/config"
	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "leviathan",
		Short:        "Self-hosted game server dashboard",
		SilenceUsage: true,
	}

	// Persistent flags are inherited by every subcommand.
	// The default is the installer's file, so on an installed machine
	// `leviathan user create` finds the same data as the service.
	cmd.PersistentFlags().String("config", config.DefaultPath(), "path to a TOML config file")

	cmd.AddCommand(newVersionCmd())
	cmd.AddCommand(newServeCmd())
	cmd.AddCommand(newUserCmd())
	cmd.AddCommand(newUpdateCmd(realSystem(), githubReleases()))
	cmd.AddCommand(newUninstallCmd(realSystem(), purgeDocker))

	return cmd
}

func Execute() error {
	return newRootCmd().Execute()
}
