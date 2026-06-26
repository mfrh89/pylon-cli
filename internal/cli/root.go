package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pylon",
	Short: "pylonOS project scaffolding and browsing",
	Long: `pylon is a CLI for pylonOS projects.

Scaffold a new project with 'pylon init', then browse issues, PRDs, memory,
and the relationship graph with 'pylon issues', 'pylon prds', etc.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
