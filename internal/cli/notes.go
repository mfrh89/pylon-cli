package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var notesCmd = &cobra.Command{
	Use:   "notes",
	Short: "Browse project notes",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		docStore := store.NewDocumentStore(root)
		docs, err := docStore.LoadAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading notes: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(docs)
		case OutputPlain:
			printNotesPlain(docs)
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
	rootCmd.AddCommand(notesCmd)
}

func printNotesPlain(docs []model.Document) {
	if len(docs) == 0 {
		fmt.Println("No notes found. Create a notes/ directory and add .md files.")
		return
	}

	titleWidth := 30
	dateWidth := 12

	fmt.Printf("%-*s %-*s %s\n", titleWidth, "TITLE", dateWidth, "UPDATED", "PATH")
	for _, doc := range docs {
		title := doc.Title
		if len(title) > titleWidth {
			title = title[:titleWidth-3] + "..."
		}

		relPath := doc.Path
		if idx := strings.Index(relPath, "notes/"); idx >= 0 {
			relPath = relPath[idx:]
		}
		if len(relPath) > 50 {
			relPath = "..." + relPath[len(relPath)-47:]
		}

		fmt.Printf("%-*s %-*s %s\n", titleWidth, title, dateWidth, doc.Updated, relPath)
	}
}
