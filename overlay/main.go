// Site-only entry point for the Pangolin CLI on OPNsense.
package main

import (
	"os"

	"github.com/fosrl/cli/cmd/up/site"
	"github.com/fosrl/cli/internal/version"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "pangolin", Version: version.Version}
	up := &cobra.Command{Use: "up", Short: "Bring up a Pangolin site"}
	up.AddCommand(site.SiteUpCmd())
	root.AddCommand(up)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
