package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var memoryCmd = &cobra.Command{
	Use:   "memory",
	Short: "Browse project memory entries",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		memStore := store.NewMemoryStore(root)
		memories, err := memStore.LoadAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading memory: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(memories)
		case OutputPlain:
			printMemoryPlain(memories)
		default:
			items := make([]ui.ListItem, len(memories))
			for i, mem := range memories {
				items[i] = ui.ListItem{
					ID:     mem.Date,
					Title:  mem.Title,
					Status: string(mem.Kind),
					Path:   mem.Path,
				}
			}
			runBrowseLoop(items)
		}
	},
}

func init() {
	rootCmd.AddCommand(memoryCmd)
}

func printMemoryPlain(memories []model.Memory) {
	fmt.Printf("%-12s %-12s %s\n", "DATE", "KIND", "TITLE")
	for _, mem := range memories {
		fmt.Printf("%-12s %-12s %s\n", mem.Date, mem.Kind, mem.Title)
	}
}
