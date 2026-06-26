# pylon-cli — Implementation Plan

## Goal

`pylon` is a Go CLI that scaffolds pylonOS projects (`pylon init` wizard) and browses
their artifacts (`pylon issues`, `pylon prds`, `pylon memory`, `pylon graph`, `pylon docs`).
It is the Go reimplementation of vaultmd-cli's browse concepts, adapted to pylonOS conventions.

## Tech Stack

- Go 1.26
- `spf13/cobra` — command framework
- `charmbracelet/bubbletea` — interactive TUI (list, filter, graph view)
- `charmbracelet/lipgloss` — ANSI styling (Catppuccin Mocha, matching vaultmd-cli)
- `charmbracelet/glow` — markdown rendering (used as library, no external binary)
- `github.com/adrg/frontmatter` — YAML frontmatter parsing
- `github.com/fsnotify/fsnotify` — file watching for live reload

## Project Structure

```
pylon-cli/
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── CLAUDE.md
├── cmd/
│   └── pylon/
│       └── main.go                    # entry point
├── internal/
│   ├── cli/                           # cobra commands
│   │   ├── root.go                    # root command, global flags
│   │   ├── init.go                    # pylon init (wizard)
│   │   ├── issues.go                  # pylon issues
│   │   ├── prds.go                    # pylon prds
│   │   ├── memory.go                  # pylon memory
│   │   ├── graph.go                   # pylon graph
│   │   ├── docs.go                    # pylon docs
│   │   └── projects.go                # pylon projects
│   ├── model/                         # domain models
│   │   ├── project.go                 # AGENTS.md + map.md + constitution.md
│   │   ├── issue.go                   # issue frontmatter + body
│   │   ├── prd.go                     # PRD frontmatter + body
│   │   ├── memory.go                  # memory frontmatter + body
│   │   ├── document.go                # free-form markdown doc
│   │   └── graph.go                   # graph model (nodes + edges)
│   ├── store/                         # file-system readers
│   │   ├── resolver.go                # walk-up to AGENTS.md with pylonOS block
│   │   ├── project_store.go           # reads AGENTS.md, map.md, constitution.md
│   │   ├── issue_store.go             # reads issues/*.md, parses frontmatter
│   │   ├── prd_store.go               # reads prds/*.md
│   │   ├── memory_store.go            # reads memory/*.md
│   │   └── document_store.go          # reads design/ and free-form docs
│   ├── scaffold/                      # pylon init
│   │   ├── wizard.go                  # interactive prompts (bubbletea)
│   │   ├── generator.go               # folder + file creation
│   │   └── templates.go              # embedded template strings (AGENTS.md, map.md, etc.)
│   ├── ui/                            # TUI components
│   │   ├── list.go                    # bubbletea list model (ports RawModeList)
│   │   ├── style.go                   # lipgloss styles (Catppuccin Mocha)
│   │   ├── graph_view.go              # graph tree renderer (box-drawing)
│   │   ├── viewer.go                  # glow renderer + editor launch
│   │   └── watcher.go                 # fsnotify live reload
│   ├── config/                        # ~/.config/pylon/config.toml
│   │   └── config.go
│   └── util/
│       ├── frontmatter.go             # YAML frontmatter parse + render
│       ├── slug.go                    # slug generation
│       └── ansistrip.go               # ANSI-aware truncate/pad
└── templates/                         # embeddable template files
    ├── agents.md.tmpl
    ├── map.md.tmpl
    ├── constitution.md.tmpl
    ├── issues_readme.md.tmpl
    ├── prds_readme.md.tmpl
    └── gitignore.tmpl
```

## Commands

### `pylon init` — Wizard

Interactive flow:
1. **Project name** — "What's your project name?" (free text)
2. **Project key** — auto-generated from name (uppercase, 2-10 chars), editable
3. **Goal** — "One-line goal?" (free text)
4. **Conventions preset** — select: All / Git only / Minimal / Custom
   - All: loop, git (trunk-based), EARS, definition of done, naming, trust boundary
   - Git only: trunk-based, conventional commits, short-lived branches
   - Minimal: just the loop + definition of done
   - Custom: user picks individual items
5. **Confirm** — show summary, proceed/cancel

Creates in CWD:
- `AGENTS.md` (pylonOS block with map.md pointer + user area below)
- `map.md` (frontmatter + artifact paths)
- `constitution.md` (frontmatter from wizard + Identity/Conventions/Glossary)
- `issues/README.md`
- `prds/README.md`
- `design/` (empty, with .gitkeep)
- `memory/` (empty, with .gitkeep)
- `.index/` (gitignored, with .gitkeep)
- `.gitignore` (if not present, or append `.index/`)

Idempotent: if `AGENTS.md` already has a pylonOS block, upsert only that block.

### `pylon issues` — Issue Browser

- Resolves project root (walk-up to `AGENTS.md` with pylonOS block)
- Reads `issues/*.md`, parses frontmatter (`type`, `id`, `title`, `status`, `project`)
- Interactive: bubbletea list, columns id/status/title, status colored
  - `Enter` — view issue via glow renderer
  - `e` — edit in `$EDITOR` / configured editor
  - `g` — toggle graph view
  - `a` — toggle show/hide done issues
  - `/` — fuzzy filter
  - `q` — quit
- `--json` — structured JSON output
- `--plain` — plain text table
- `--all` — include done issues
- `--sort` — id | status | updated (default: id)

### `pylon prds` — PRD Browser

- Reads `prds/*.md`, parses frontmatter (`type`, `id`, `title`, `status`, `project`)
- Same interactive pattern as issues
- Shows derived issues (scans issue files for `prd:` frontmatter or PRD ID in notes)

### `pylon memory` — Memory Browser

- Reads `memory/*.md`, parses frontmatter (`type`, `kind`, `date`, `title`, `project`)
- Sorted by date (newest first)
- Shows kind badge (decision/learning/reference)
- Same view/edit pattern

### `pylon graph` — Relationship Graph

- Builds graph from all artifacts:
  - Project → PRDs
  - PRD → Issues (from `prd:` frontmatter in issues or Derived work section in PRDs)
  - Issue → Memory (from decision markers)
  - Memory → Artifacts (from referenced IDs)
- Renders as box-drawing tree (ports GraphTreeView concept)
- Interactive: collapse/expand nodes, navigate with j/k

### `pylon docs` — Document Browser

- Reads `design/` and any free-form `.md` files (excluding managed dirs/files)
- Tree view grouped by folder
- Same view/edit pattern

### `pylon projects` — Project Info

- Shows current project: key, name, goal, status
- Counts: issues by status, PRDs by status, memory entries
- Resolved path

## Global Flags

```
Flags:
      --json          structured JSON output (disables interactive)
      --plain         plain text even on TTY
      --project path  explicit project root (default: walk-up to AGENTS.md)
  -h, --help           help
```

## Config

`~/.config/pylon/config.toml`:
```toml
editor = ""           # override $EDITOR
glow_style = "dark"   # glow style
issue_row_gap = false # blank line between issue rows
```

Env vars:
- `PYLON_PROJECT` — project root (like `VAULTMD_VAULT`)
- `PYLON_EDITOR` — editor override
- `NO_COLOR` — disable ANSI

## Tasks (execution-ready)

### Phase 1: Foundation
- [ ] T1: Go module init, cobra skeleton, root command
- [ ] T2: Global flags (--json/--plain/--project), output mode resolver
- [ ] T3: Project resolver (walk-up to AGENTS.md with pylonOS block)
- [ ] T4: Model definitions (project, issue, prd, memory, document, graph)
- [ ] T5: Frontmatter parser + renderer
- [ ] T6: Slug utility
- [ ] T7: ANSI-aware truncate/pad utility
- [ ] T8: Lipgloss styles (Catppuccin Mocha)

### Phase 2: Stores
- [ ] T9: ProjectStore (AGENTS.md + map.md + constitution.md reader)
- [ ] T10: IssueStore (issues/*.md reader + parser)
- [ ] T11: PRDStore (prds/*.md reader + parser)
- [ ] T12: MemoryStore (memory/*.md reader + parser)
- [ ] T13: DocumentStore (design/ + free-form docs reader)
- [ ] T14: GraphModel builder (nodes + edges from all stores)

### Phase 3: pylon init
- [ ] T15: Template strings (AGENTS.md, map.md, constitution.md, READMEs, gitignore)
- [ ] T16: Wizard (bubbletea prompts: name, key, goal, conventions preset)
- [ ] T17: Generator (folder scaffolding + file writing)
- [ ] T18: Idempotent upsert (pylonOS block detection + replacement)

### Phase 4: Browse Commands
- [ ] T19: UI list component (bubbletea, fuzzy filter, status colors)
- [ ] T20: Glow viewer integration (render markdown in terminal)
- [ ] T21: Editor launch ($EDITOR / config / fallback)
- [ ] T22: File watcher (fsnotify live reload)
- [ ] T23: Graph view renderer (box-drawing tree)
- [ ] T24: `pylon issues` command
- [ ] T25: `pylon prds` command
- [ ] T26: `pylon memory` command
- [ ] T27: `pylon graph` command
- [ ] T28: `pylon docs` command
- [ ] T29: `pylon projects` command

### Phase 5: Polish
- [ ] T30: Config file (~/.config/pylon/config.toml)
- [ ] T31: Makefile (build, install, clean)
- [ ] T32: README.md
- [ ] T33: CLAUDE.md
- [ ] T34: Tests (frontmatter, slug, graph model, resolver, scaffold idempotency)
