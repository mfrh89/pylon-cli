package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/store"
	"github.com/spf13/cobra"
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "Show current project info",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := resolveProjectRoot()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		projectStore := store.NewProjectStore(root)
		project, err := projectStore.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading project: %v\n", err)
			os.Exit(1)
		}

		issueStore := store.NewIssueStore(root)
		issues, _ := issueStore.LoadAll(true)

		prdStore := store.NewPRDStore(root)
		prds, _ := prdStore.LoadAll()

		memStore := store.NewMemoryStore(root)
		memories, _ := memStore.LoadAll()

		mode := resolveOutputMode()
		switch mode {
		case OutputJSON:
			type projectInfo struct {
				Name          string `json:"name"`
				Key           string `json:"key"`
				Goal          string `json:"goal"`
				Path          string `json:"path"`
				IssueCount    int    `json:"issueCount"`
				PRDCount      int    `json:"prdCount"`
				MemoryCount   int    `json:"memoryCount"`
			}
			info := projectInfo{
				Name:        project.Name,
				Key:         project.Key,
				Goal:        project.Goal,
				Path:        root,
				IssueCount:  len(issues),
				PRDCount:    len(prds),
				MemoryCount: len(memories),
			}
			printJSON(info)
		default:
			fmt.Printf("Project: %s\n", project.Name)
			fmt.Printf("Key:     %s\n", project.Key)
			fmt.Printf("Goal:    %s\n", project.Goal)
			fmt.Printf("Path:    %s\n", root)
			fmt.Printf("\nIssues:  %d\n", len(issues))
			fmt.Printf("PRDs:    %d\n", len(prds))
			fmt.Printf("Memory:  %d\n", len(memories))
		}
	},
}

func init() {
	rootCmd.AddCommand(projectsCmd)
}
