package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Generator struct {
	Input *WizardInput
	Root  string
}

func NewGenerator(input *WizardInput, root string) *Generator {
	return &Generator{Input: input, Root: root}
}

func (g *Generator) Generate() error {
	if err := g.createDirs(); err != nil {
		return err
	}

	files := map[string]string{
		"AGENTS.md":       AgentsMDTemplate(g.Input.Name),
		"map.md":          MapMDTemplate(g.Input.Name, g.Input.Key),
		"constitution.md": ConstitutionTemplate(*g.Input),
		"issues/README.md": IssuesReadmeTemplate(g.Input.Key),
		"prds/README.md":  PRDsReadmeTemplate(),
		".gitignore":      GitignoreTemplate(),
	}

	for relPath, content := range files {
		fullPath := filepath.Join(g.Root, relPath)
		exists := false
		if _, err := os.Stat(fullPath); err == nil {
			exists = true
		}

		if exists && relPath == "AGENTS.md" {
			if err := g.upsertAgentsBlock(fullPath, content); err != nil {
				return err
			}
			continue
		}

		if exists && relPath == ".gitignore" {
			if err := g.appendToGitignore(fullPath, ".index/"); err != nil {
				return err
			}
			continue
		}

		if exists {
			continue
		}

		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("writing %s: %w", relPath, err)
		}
	}

	return nil
}

func (g *Generator) createDirs() error {
	dirs := []string{
		"issues",
		"prds",
		"design",
		"memory",
		".index",
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(g.Root, dir)
		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return fmt.Errorf("creating dir %s: %w", dir, err)
		}

		gitkeep := filepath.Join(fullPath, ".gitkeep")
		if _, err := os.Stat(gitkeep); err != nil {
			os.WriteFile(gitkeep, []byte(""), 0644)
		}
	}

	return nil
}

func (g *Generator) upsertAgentsBlock(path, newContent string) error {
	existing, err := os.ReadFile(path)
	if err != nil {
		return os.WriteFile(path, []byte(newContent), 0644)
	}

	existingStr := string(existing)

	startMarker := "<!-- ===== START pylonOS ===== -->"
	endMarker := "<!-- ===== END pylonOS ===== -->"

	startIdx := strings.Index(existingStr, startMarker)
	endIdx := strings.Index(existingStr, endMarker)

	if startIdx == -1 || endIdx == -1 {
		return os.WriteFile(path, []byte(newContent), 0644)
	}

	endIdx += len(endMarker)

	before := existingStr[:startIdx]
	after := existingStr[endIdx:]

	blockStart := strings.Index(newContent, startMarker)
	blockEnd := strings.Index(newContent, endMarker) + len(endMarker)

	newBlock := newContent[blockStart:blockEnd]

	result := before + newBlock + after
	return os.WriteFile(path, []byte(result), 0644)
}

func (g *Generator) appendToGitignore(path, entry string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return os.WriteFile(path, []byte(entry), 0644)
	}

	if strings.Contains(string(content), entry) {
		return nil
	}

	result := string(content)
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	result += entry + "\n"

	return os.WriteFile(path, []byte(result), 0644)
}
