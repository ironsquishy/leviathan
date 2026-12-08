package cli

import (
	"encoding/json"
	"fmt"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
	"github.com/spf13/cobra"
)

type versionInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

func newVersionCmd() *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the leviathan version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()

			if asJSON {
				info := versionInfo{
					Version: buildinfo.Version,
					Commit:  buildinfo.Commit,
					Date:    buildinfo.Date,
				}

				return json.NewEncoder(out).Encode(info)
			}

			_, err := fmt.Fprintf(out, "leviathan %s (commit: %s, built: %s)\n", buildinfo.Version, buildinfo.Commit, buildinfo.Date)

			return err
		},
	}

	cmd.Flags().BoolVar(&asJSON, "json", false, "print version info as JSON")

	return cmd
}
