package config

import (
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Editor      string
	GlowStyle   string
	IssueRowGap bool
}

func Default() *Config {
	return &Config{
		Editor:    "",
		GlowStyle: "dark",
	}
}

func Load() *Config {
	cfg := Default()

	path := configPath()
	content, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		val = strings.Trim(val, `"`)

		switch key {
		case "editor":
			cfg.Editor = val
		case "glow_style":
			cfg.GlowStyle = val
		case "issue_row_gap":
			cfg.IssueRowGap = val == "true"
		}
	}

	return cfg
}

func configPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "pylon", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.toml"
	}
	return filepath.Join(home, ".config", "pylon", "config.toml")
}
