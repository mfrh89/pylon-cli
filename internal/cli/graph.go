package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var graphCmd = &cobra.Command{
	Use:   "graph",
	Short: "Show the relationship graph of all artifacts",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		builder := store.NewGraphBuilder(root)
		graph, err := builder.Build()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error building graph: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(graph)
		case OutputPlain:
			fmt.Println(ui.RenderGraph(graph))
		default:
			fmt.Println(ui.RenderGraph(graph))
		}
	},
}

func init() {
	rootCmd.AddCommand(graphCmd)
}
