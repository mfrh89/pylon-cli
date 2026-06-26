package cli

import (
	"fmt"
	"os"

	"github.com/mfrh89/pylon-cli/internal/ui"
)

func runBrowseLoop(items []ui.ListItem) {
	if len(items) == 0 {
		fmt.Println("No items found.")
		return
	}

	var state *ui.RunListState

	for {
		action, nextState := ui.RunListItemState(items, state)
		state = nextState

		switch action.Action {
		case "quit", "":
			return
		case "view", "edit":
			runEditor(action.Path)
		}
	}
}

func runEditor(path string) {
	cmd, err := ui.EditorCmd(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Println("Press Enter to continue...")
		fmt.Scanln()
		return
	}

	fmt.Print("\033[2J\033[H")

	tty, ttyErr := os.Open("/dev/tty")
	if ttyErr == nil {
		defer tty.Close()
		cmd.Stdin = tty
	} else {
		cmd.Stdin = os.Stdin
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running editor: %v\n", err)
		fmt.Println("Press Enter to continue...")
		fmt.Scanln()
	}
}
