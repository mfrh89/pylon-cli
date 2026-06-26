# pylon-cli

A CLI for [pylonOS](https://github.com/mfrh89/pylonos) projects.

## Install

```bash
make install
```

Or build manually:

```bash
go build -o pylon ./cmd/pylon/
```

## Usage

### Scaffold a new project

```bash
cd my-project/
pylon init
```

Runs an interactive wizard that creates the pylonOS folder structure:

```
AGENTS.md          # anchor — one pointer to map.md
map.md             # where each artifact lives
constitution.md    # identity, conventions, glossary
issues/            # KEY-NNNN-slug.md
prds/              # prd-NNNN-slug.md
design/            # optional design docs
memory/            # YYYY-MM-DD-slug.md
.index/            # generated, git-ignored
```

### Browse artifacts

```bash
pylon issues       # interactive issue browser
pylon prds         # PRD browser
pylon memory       # memory entries (decisions, learnings)
pylon graph         # relationship graph (project -> PRDs -> issues)
pylon docs          # free-form documents and design docs
pylon projects      # project overview and counts
```

### Output modes

```bash
pylon issues                    # interactive (default on TTY)
pylon issues --plain            # plain text table
pylon issues --json             # JSON output
pylon issues --all              # include done/cancelled
pylon issues --sort status      # sort by: id | status | updated
```

### Global flags

```
--project <path>    explicit project root (default: walk-up to AGENTS.md)
--json              structured JSON output
--plain             plain text even on TTY
```

### Config

`~/.config/pylon/config.toml`:

```toml
editor = "micro"       # override $EDITOR
glow_style = "dark"    # glow markdown style
issue_row_gap = false  # blank line between rows
```

Environment variables:
- `PYLON_PROJECT` — project root
- `PYLON_EDITOR` — editor override
- `NO_COLOR` — disable ANSI colors

## Tech Stack

- Go 1.26
- [cobra](https://github.com/spf13/cobra) — CLI framework
- [bubbletea](https://github.com/charmbracelet/bubbletea) — interactive TUI
- [lipgloss](https://github.com/charmbracelet/lipgloss) — ANSI styling (Catppuccin Mocha)
- [glamour](https://github.com/charmbracelet/glamour) — markdown rendering
