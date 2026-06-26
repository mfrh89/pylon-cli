package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var prdsCmd = &cobra.Command{
	Use:   "prds",
	Short: "Browse project PRDs",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		prdStore := store.NewPRDStore(root)
		prds, err := prdStore.LoadAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading PRDs: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(prds)
		case OutputPlain:
			printPRDsPlain(prds)
		default:
			items := make([]ui.ListItem, len(prds))
			for i, prd := range prds {
				items[i] = ui.ListItem{
					ID:     prd.ID,
					Title:  prd.Title,
					Status: string(prd.Status),
					Path:   prd.Path,
				}
			}
			runBrowseLoop(items)
		}
	},
}

func init() {
	rootCmd.AddCommand(prdsCmd)
}

func printPRDsPlain(prds []model.PRD) {
	fmt.Printf("%-16s %-14s %s\n", "ID", "STATUS", "TITLE")
	for _, prd := range prds {
		fmt.Printf("%-16s %-14s %s\n", prd.ID, prd.Status, prd.Title)
	}
}
