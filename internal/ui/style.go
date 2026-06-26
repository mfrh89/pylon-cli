package ui

import "github.com/charmbracelet/lipgloss"

var (
	CatppuccinBase   = lipgloss.Color("#1e1e2e")
	CatppuccinText    = lipgloss.Color("#cdd6f4")
	CatppuccinRed     = lipgloss.Color("#f38ba8")
	CatppuccinGreen   = lipgloss.Color("#a6e3a1")
	CatppuccinYellow  = lipgloss.Color("#f9e2af")
	CatppuccinBlue    = lipgloss.Color("#89b4fa")
	CatppuccinMauve   = lipgloss.Color("#cba6f7")
	CatppuccinSurface0 = lipgloss.Color("#313244")
	CatppuccinOverlay0 = lipgloss.Color("#6c7086")

	StatusTodoStyle = lipgloss.NewStyle().Foreground(CatppuccinYellow)
	StatusActiveStyle = lipgloss.NewStyle().Foreground(CatppuccinBlue)
	StatusDoneStyle = lipgloss.NewStyle().Foreground(CatppuccinGreen)
	StatusCancelledStyle = lipgloss.NewStyle().Foreground(CatppuccinOverlay0)

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(CatppuccinText)

	DimStyle = lipgloss.NewStyle().
			Foreground(CatppuccinOverlay0)

	HighlightStyle = lipgloss.NewStyle().
			Foreground(CatppuccinMauve).

			Bold(true)

	BorderStyle = lipgloss.NewStyle().
			BorderForeground(CatppuccinSurface0)

	IDStyle = lipgloss.NewStyle().
		Foreground(CatppuccinBlue).
		Bold(true)

	KindStyle = lipgloss.NewStyle().
		Foreground(CatppuccinMauve)

	FilterPromptStyle = lipgloss.NewStyle().
				Foreground(CatppuccinYellow).
				Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(CatppuccinOverlay0).
			Italic(true)
)

func StatusColor(status string) lipgloss.Style {
	switch status {
	case "todo", "draft", "backlog":
		return StatusTodoStyle
	case "in-progress", "active", "open":
		return StatusActiveStyle
	case "done", "shipped", "archived":
		return StatusDoneStyle
	case "cancelled", "rejected", "paused":
		return StatusCancelledStyle
	default:
		return lipgloss.NewStyle().Foreground(CatppuccinText)
	}
}
