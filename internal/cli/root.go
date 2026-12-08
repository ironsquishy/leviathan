// Package cli defines Leviathan's command-line interface using cobra.
package cli

import "github.com/spf13/cobra"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "leviathan",
		Short:        "Self-hosted game server dashboard",
		SilenceUsage: true,
	}

	cmd.AddCommand(newVersionCmd())

	return cmd
}

func Execute() error {
	return newRootCmd().Execute()
}
