package ui

import (
	"fmt"
	"os"
	"os/exec"
)

func EditorCmd(path string) (*exec.Cmd, error) {
	editor := resolveEditor()
	if editor == "" {
		return nil, fmt.Errorf("no editor found (set $EDITOR or $VISUAL)")
	}
	cmd := exec.Command(editor, path)
	return cmd, nil
}

func resolveEditor() string {
	if e := os.Getenv("PYLON_EDITOR"); e != "" {
		return e
	}
	if e := os.Getenv("EDITOR"); e != "" {
		return e
	}
	if e := os.Getenv("VISUAL"); e != "" {
		return e
	}
	for _, candidate := range []string{"nvim", "micro", "nano", "vi"} {
		if _, err := exec.LookPath(candidate); err == nil {
			return candidate
		}
	}
	return ""
}
