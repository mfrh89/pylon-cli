package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mfrh89/pylon-cli/internal/store"
)

func TestGenerate_CreatesAllFiles(t *testing.T) {
	tmpDir := t.TempDir()

	input := &WizardInput{
		Name:              "Test Project",
		Key:               "TP",
		Goal:              "A test project",
		ConventionsPreset: "all",
	}

	gen := NewGenerator(input, tmpDir)
	if err := gen.Generate(); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	expectedFiles := []string{
		"AGENTS.md",
		"map.md",
		"constitution.md",
		"issues/README.md",
		"prds/README.md",
		".gitignore",
		"issues/.gitkeep",
		"prds/.gitkeep",
		"design/.gitkeep",
		"memory/.gitkeep",
		".index/.gitkeep",
	}

	for _, file := range expectedFiles {
		path := filepath.Join(tmpDir, file)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected file %s: %v", file, err)
		}
	}
}

func TestGenerate_AGENTSMDHasPylonOSBlock(t *testing.T) {
	tmpDir := t.TempDir()

	input := &WizardInput{
		Name:              "Test",
		Key:               "TST",
		Goal:              "Test goal",
		ConventionsPreset: "all",
	}

	gen := NewGenerator(input, tmpDir)
	if err := gen.Generate(); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading AGENTS.md: %v", err)
	}

	if !strings.Contains(string(content), store.PylonOSStart) {
		t.Error("AGENTS.md missing pylonOS START block")
	}
	if !strings.Contains(string(content), store.PylonOSEnd) {
		t.Error("AGENTS.md missing pylonOS END block")
	}
}

func TestGenerate_IdempotentAgentsBlock(t *testing.T) {
	tmpDir := t.TempDir()

	agentsContent := `# My Project

Some user content here.

<!-- ===== START pylonOS ===== -->
OLD BLOCK
<!-- ===== END pylonOS ===== -->

More user content below.
`
	if err := os.WriteFile(filepath.Join(tmpDir, "AGENTS.md"), []byte(agentsContent), 0644); err != nil {
		t.Fatalf("writing AGENTS.md: %v", err)
	}

	input := &WizardInput{
		Name:              "New Name",
		Key:               "NN",
		Goal:              "New goal",
		ConventionsPreset: "all",
	}

	gen := NewGenerator(input, tmpDir)
	if err := gen.Generate(); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading AGENTS.md: %v", err)
	}

	str := string(content)

	if strings.Contains(str, "OLD BLOCK") {
		t.Error("old block should be replaced")
	}

	if !strings.Contains(str, "Some user content here.") {
		t.Error("user content before block should be preserved")
	}
	if !strings.Contains(str, "More user content below.") {
		t.Error("user content after block should be preserved")
	}
	if !strings.Contains(str, store.PylonOSStart) {
		t.Error("new pylonOS block should be present")
	}
}

func TestGenerate_ConstitutionHasConventions(t *testing.T) {
	tmpDir := t.TempDir()

	input := &WizardInput{
		Name:              "Test",
		Key:               "TST",
		Goal:              "Test goal",
		ConventionsPreset: "git",
	}

	gen := NewGenerator(input, tmpDir)
	if err := gen.Generate(); err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmpDir, "constitution.md"))
	if err != nil {
		t.Fatalf("reading constitution.md: %v", err)
	}

	str := string(content)
	if !strings.Contains(str, "Trunk-based") {
		t.Error("constitution should contain trunk-based conventions")
	}
	if !strings.Contains(str, "key: TST") {
		t.Error("constitution should contain the project key")
	}
}
