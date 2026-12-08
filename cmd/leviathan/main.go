// Command leviathan is the entry point for the Leviathan game server dashboard.
//
// Keep this file tiny: it should only hand off to the cli package and turn
// an error into a non-zero exit code.
package main

import (
	"os"

	"github.com/ironsquishy/leviathan/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
