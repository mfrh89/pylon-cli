package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/scaffold"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Scaffold a new pylonOS project in the current directory",
	Long: `Scaffold a new pylonOS project in the current directory.

Creates AGENTS.md, map.md, constitution.md, issues/, prds/, design/, memory/, .index/
based on pylonOS conventions. Runs an interactive wizard to collect project name,
key, goal, and conventions preset.`,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		input, err := scaffold.RunWizard()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		gen := scaffold.NewGenerator(input, cwd)
		if err := gen.Generate(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\nCreated pylonOS project '%s' (key: %s) in %s\n", input.Name, input.Key, cwd)
		fmt.Println("\nNext steps:")
		fmt.Println("  - Edit constitution.md to refine your conventions")
		fmt.Println("  - Create your first issue: pylon issues --new")
		fmt.Println("  - Browse artifacts: pylon issues, pylon prds, pylon graph")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
