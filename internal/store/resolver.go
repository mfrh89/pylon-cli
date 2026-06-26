package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	PylonOSStart = "<!-- ===== START pylonOS ===== -->"
	PylonOSEnd   = "<!-- ===== END pylonOS ===== -->"
)

func HasPylonOSBlock(content string) bool {
	return strings.Contains(content, PylonOSStart) && strings.Contains(content, PylonOSEnd)
}

func FindProjectRoot(startDir string) (string, error) {
	dir := startDir
	for {
		agentsPath := filepath.Join(dir, "AGENTS.md")
		content, err := os.ReadFile(agentsPath)
		if err == nil && HasPylonOSBlock(string(content)) {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no pylonOS project found (no AGENTS.md with pylonOS block in %s or any parent)", startDir)
		}
		dir = parent
	}
}
