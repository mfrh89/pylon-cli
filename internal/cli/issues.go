package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/mfrh89/pylon-cli/internal/ui"
	"github.com/spf13/cobra"
)

var issuesCmd = &cobra.Command{
	Use:   "issues",
	Short: "Browse project issues",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		showAll, _ := cmd.Flags().GetBool("all")
		sortBy, _ := cmd.Flags().GetString("sort")

		issueStore := store.NewIssueStore(root)
		issues, err := issueStore.LoadAll(showAll)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading issues: %v\n", err)
			os.Exit(1)
		}

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			printJSON(issues)
		case OutputPlain:
			printIssuesPlain(issues)
		default:
			items := make([]ui.ListItem, len(issues))
			for i, iss := range issues {
				items[i] = ui.ListItem{
					ID:     iss.ID,
					Title:  iss.Title,
					Status: string(iss.Status),
					Path:   iss.Path,
				}
			}
			runBrowseLoop(items)
		}
		_ = sortBy
	},
}

func init() {
	rootCmd.AddCommand(issuesCmd)
	issuesCmd.Flags().BoolP("all", "a", false, "include done/cancelled issues")
	issuesCmd.Flags().StringP("sort", "s", "id", "sort by: id | status | updated")
}

func printIssuesPlain(issues []model.Issue) {
	fmt.Printf("%-14s %-14s %s\n", "ID", "STATUS", "TITLE")
	for _, iss := range issues {
		fmt.Printf("%-14s %-14s %s\n", iss.ID, iss.Status, iss.Title)
	}
}

func printJSON(v interface{}) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
