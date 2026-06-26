package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Browse free-form documents and design docs",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		docStore := store.NewDocumentStore(root)
		docs, err := docStore.LoadAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading docs: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(docs)
		case OutputPlain:
			printDocsPlain(docs)
		default:
			items := make([]ui.ListItem, len(docs))
			for i, doc := range docs {
				items[i] = ui.ListItem{
					ID:     doc.Title,
					Title:  doc.Title,
					Status: doc.Updated,
					Path:   doc.Path,
				}
			}
			runBrowseLoop(items)
		}
	},
}

func init() {
	rootCmd.AddCommand(docsCmd)
}

func printDocsPlain(docs []model.Document) {
	fmt.Printf("%-30s %-12s %s\n", "TITLE", "UPDATED", "PATH")
	for _, doc := range docs {
		fmt.Printf("%-30s %-12s %s\n", doc.Title, doc.Updated, doc.Path)
	}
}
