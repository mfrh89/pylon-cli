package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

type GlobalOptions struct {
	ProjectPath string
	JSON        bool
	Plain       bool
}

var globalOpts GlobalOptions

func init() {
	rootCmd.PersistentFlags().StringVar(&globalOpts.ProjectPath, "project", "", "explicit project root (default: walk-up to AGENTS.md)")
	rootCmd.PersistentFlags().BoolVar(&globalOpts.JSON, "json", false, "structured JSON output (disables interactive)")
	rootCmd.PersistentFlags().BoolVar(&globalOpts.Plain, "plain", false, "plain text even on TTY")
	rootCmd.MarkFlagsMutuallyExclusive("json", "plain")
}

type OutputMode int

const (
	OutputInteractive OutputMode = iota
	OutputJSON
	OutputPlain
)

func resolveOutputMode() OutputMode {
	if globalOpts.JSON {
		return OutputJSON
	}
	if globalOpts.Plain {
		return OutputPlain
	}
	if !isTTY() {
		return OutputPlain
	}
	return OutputInteractive
}

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func resolveProjectRoot() (string, error) {
	if globalOpts.ProjectPath != "" {
		abs, err := filepath.Abs(globalOpts.ProjectPath)
		if err != nil {
			return "", err
		}
		return abs, nil
	}

	if env := os.Getenv("PYLON_PROJECT"); env != "" {
		return env, nil
	}

	return walkUpToAgentsMD()
}

func walkUpToAgentsMD() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := cwd
	for {
		agentsPath := filepath.Join(dir, "AGENTS.md")
		if _, err := os.Stat(agentsPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no pylonOS project found (no AGENTS.md with pylonOS block in %s or any parent directory)", cwd)
		}
		dir = parent
	}
}
