# pylon-cli

## Stack
- Go 1.26
- cobra (CLI framework)
- bubbletea (interactive TUI)
- lipgloss (ANSI styling, Catppuccin Mocha)
- glamour (markdown rendering)
- fsnotify (file watching)

## Structure
- `cmd/pylon/main.go` — entry point
- `internal/cli/` — cobra commands (root, init, issues, prds, memory, graph, notes, projects)
- `internal/model/` — domain models (project, issue, prd, memory, document, graph)
- `internal/store/` — file-system readers (resolver, project/issue/prd/memory/document stores, graph builder)
- `internal/scaffold/` — pylon init wizard, generator, templates
- `internal/ui/` — TUI components (list, graph view, viewer, styles)
- `internal/config/` — TOML config reader
- `internal/util/` — frontmatter, slug, ANSI helpers

## Key Commands
- `make build` — build binary
- `make run ARGS="issues"` — run with args
- `make install` — install to ~/.local/bin
- `go test ./...` — run tests

## Conventions
- Conventional Commits
- Trunk-based: short-lived `feat/`, `fix/`, `chore/` branches
- Markdown is the source of truth (pylonOS convention)
- Frontmatter: YAML, flat key-value pairs
- Catppuccin Mocha color palette for all terminal output

## Architecture
- Stores are read-only file-system readers. They parse frontmatter and return model structs.
- The graph builder aggregates all stores into a node/edge model.
- UI components use bubbletea for interactive mode, with --json/--plain fallbacks.
- The scaffold package generates pylonOS-compliant project structures from wizard input.
- AGENTS.md generation is idempotent: the pylonOS block (between START/END markers) is upserted, user content outside the block is preserved.
