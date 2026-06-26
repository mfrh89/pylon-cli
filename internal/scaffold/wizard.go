package scaffold

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/util"
)

func RunWizard() (*WizardInput, error) {
	reader := bufio.NewReader(os.Stdin)

	name := prompt(reader, "Project name", "")
	if name == "" {
		return nil, fmt.Errorf("project name is required")
	}

	defaultKey := util.MakeKey(name)
	key := prompt(reader, "Project key (short uppercase code)", defaultKey)
	if key == "" {
		key = defaultKey
	}
	key = strings.ToUpper(key)

	goal := prompt(reader, "One-line goal", "")
	if goal == "" {
		goal = "Define the goal in constitution.md"
	}

	preset := promptConventions(reader)

	input := &WizardInput{
		Name:             name,
		Key:              key,
		Goal:             goal,
		ConventionsPreset: preset,
	}

	fmt.Println()
	fmt.Printf("  Name:        %s\n", input.Name)
	fmt.Printf("  Key:         %s\n", input.Key)
	fmt.Printf("  Goal:        %s\n", input.Goal)
	fmt.Printf("  Conventions: %s\n", input.ConventionsPreset)
	fmt.Println()

	confirm := prompt(reader, "Create project? (y/n)", "y")
	if !strings.HasPrefix(strings.ToLower(confirm), "y") {
		return nil, fmt.Errorf("aborted")
	}

	return input, nil
}

func prompt(reader *bufio.Reader, label, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func promptConventions(reader *bufio.Reader) string {
	fmt.Println()
	fmt.Println("Conventions preset:")
	fmt.Println("  1) All (loop, git, EARS, definition of done, naming, trust boundary)")
	fmt.Println("  2) Git only (trunk-based, conventional commits, naming)")
	fmt.Println("  3) Minimal (just the loop + definition of done)")
	fmt.Println("  4) Custom (pick individual items)")
	choice := prompt(reader, "Choose", "1")

	switch choice {
	case "1":
		return string(PresetAll)
	case "2":
		return string(PresetGit)
	case "3":
		return string(PresetMinimal)
	case "4":
		return string(PresetCustom)
	default:
		return string(PresetAll)
	}
}
