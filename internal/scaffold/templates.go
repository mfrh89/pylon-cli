package scaffold

import (
	"fmt"
	"strings"
	"time"
)

type WizardInput struct {
	Name              string
	Key               string
	Goal              string
	ConventionsPreset string
}

type ConventionsPreset string

const (
	PresetAll     ConventionsPreset = "all"
	PresetGit     ConventionsPreset = "git"
	PresetMinimal ConventionsPreset = "minimal"
	PresetCustom  ConventionsPreset = "custom"
)

func AgentsMDTemplate(name string) string {
	return fmt.Sprintf(`# %s - Project Anchor

The anchor points; artifacts carry. One pointer to the map; all content lives behind it.

`, name) +
		"<!-- ===== START pylonOS ===== -->\n" +
		"<!-- Managed by pylonOS. Content outside this block is yours and is preserved. -->\n\n" +
		"**Map:** [`map.md`](map.md)\n\n" +
		"Before acting, read the map. It lists where the constitution, PRDs, issues, and memory live,\n" +
		"and how to reach them. Then follow the conventions in [`constitution.md`](constitution.md).\n\n" +
		"<!-- ===== END pylonOS ===== -->\n\n" +
		"<!-- Your own instructions can go below; they survive anchor regeneration. -->\n"
}

func MapMDTemplate(name, key string) string {
	return fmt.Sprintf(`---
type: map
project: %s
key: %s
---

# Map - %s

Where each artifact lives and how to reach it. This is the **authored** map (Levels 0-1);
at Level 2 the same map is served by the server.

`, name, key, name) +
		"```\n" +
		"constitution -> ./constitution.md\n" +
		"prds         -> ./prds/\n" +
		"design       -> ./design/        (optional, when a feature needs a connected picture)\n" +
		"issues       -> ./issues/\n" +
		"memory       -> ./memory/        (local database: ./.index - hybrid keyword + semantic, generated at L1)\n\n" +
		"state        -> derived: status read from issues/*.md\n" +
		"decisions    -> assembled: memory entries of kind \"decision\" + in-flow \"decision:\" markers\n" +
		"```\n\n" +
		fmt.Sprintf("**Notes**\n"+
			"- Only active artifacts appear. No discovery line until discovery starts.\n"+
			"- `.index/` is **generated** from the Markdown (Level 1) - not authored, not committed.\n"+
			"- Hybrid option: to keep issues in an external tracker instead of local files, point the\n"+
			"  `issues` line at that tool (e.g. `issues -> Linear, team %s`) and add an `access` line\n"+
			"  naming the connector.\n", key)
}

func ConstitutionTemplate(input WizardInput) string {
	now := time.Now().Format("2006-01-02")

	var conventions string
	switch input.ConventionsPreset {
	case string(PresetAll):
		conventions = allConventions()
	case string(PresetGit):
		conventions = gitConventions()
	case string(PresetMinimal):
		conventions = minimalConventions()
	default:
		conventions = allConventions()
	}

	return fmt.Sprintf(`---
project: %s
key: %s
goal: %s
version: 0.1
updated: %s
---

# %s - Constitution

## Identity

**Vision:** %s

## Conventions

%s

## Glossary

| Term | Meaning here |
|---|---|
| *(add project-specific terms)* | *(what they mean in this project)* |

---

*v0.1 - %s - format: constitution-spec.md*
`, input.Name, input.Key, input.Goal, now, input.Name, input.Goal, conventions, now)
}

func allConventions() string {
	return `How we work. An agent follows these; a person may widen them and owns what follows.

- **The loop.** Every unit of work: capture intent -> do -> review -> accept. The decisive step
  is review.
- **Trust boundary.** Small and reversible runs free; anything that touches production,
  payments, or customer data asks first.
- **Review sets the pace.** Start only as much as you can review well.
- **Acceptance criteria - EARS.** Where an issue needs testable criteria, write them in EARS
  (` + "`WHEN <trigger> THE SYSTEM SHALL <response>`" + `). See ` + "`issues/`" + ` for an example.
- **Definition of done (baseline).** Intent captured and linked; output exists as an artifact;
  reviewed and accepted by a person; any decision recorded in place. Item-specific criteria
  live on the issue, not here.
- **Git - trunk-based.** Short-lived feature branches (` + "`feat/`, `fix/`, `chore/`" + `), merge to ` + "`main`" + `
  with --no-ff, delete after merge. Conventional Commits.
- **Where things live.** See ` + "`map.md`" + `. Markdown is the source of truth.
- **Naming.** Issues ` + "`issues/KEY-NNNN-slug.md`" + `; PRDs ` + "`prds/prd-NNNN-slug.md`" + `;
  memory ` + "`memory/YYYY-MM-DD-slug.md`" + `.`
}

func gitConventions() string {
	return `How we work with Git.

- **Trunk-based.** Short-lived feature branches (` + "`feat/`, `fix/`, `chore/`" + `), merge to ` + "`main`" + `
  with --no-ff, delete after merge. Conventional Commits.
- **Where things live.** See ` + "`map.md`" + `. Markdown is the source of truth.
- **Naming.** Issues ` + "`issues/KEY-NNNN-slug.md`" + `; PRDs ` + "`prds/prd-NNNN-slug.md`" + `;
  memory ` + "`memory/YYYY-MM-DD-slug.md`" + `.`
}

func minimalConventions() string {
	return `How we work.

- **The loop.** Every unit of work: capture intent -> do -> review -> accept.
- **Definition of done (baseline).** Intent captured and linked; output exists as an artifact;
  reviewed and accepted by a person; any decision recorded in place.
- **Where things live.** See ` + "`map.md`" + `. Markdown is the source of truth.`
}

func IssuesReadmeTemplate(key string) string {
	return fmt.Sprintf(`# Issues

Issues live here as Markdown, one per unit of work, derived from PRDs or raised directly.

Naming: ` + "`%s-NNNN-slug.md`" + `. Format: issue-spec.md.
Each issue follows the loop: capture intent -> do -> review -> accept (see ../AGENTS.md).
`, key)
}

func PRDsReadmeTemplate() string {
	return `# PRDs

PRDs live here as Markdown, one per feature or initiative, produced at Discovery output
(AI drafts, a person signs off).

Naming: ` + "`prd-NNNN-slug.md`" + `. Format: prd-spec.md.
Issues derive from a PRD (see ../issues/).
`
}

func GitignoreTemplate() string {
	return `.index/
`
}

func processTemplate(s string) string {
	return strings.ReplaceAll(s, "%%NEEDS_ESCAPE%%", "")
}
