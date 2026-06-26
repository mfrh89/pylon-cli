package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mfrh89/pylon-cli/internal/util"
)

type ListItem struct {
	ID     string
	Title  string
	Status string
	Detail string
	Path   string
}

type RunListAction struct {
	Action string // "view", "edit", or "quit"
	Path   string
}

type RunListState struct {
	Cursor     int
	FilterText string
	ShowAll    bool
}

type listModel struct {
	items      []ListItem
	filtered   []ListItem
	cursor     int
	filterMode bool
	filterText string
	showAll    bool
	width      int
	height     int
	result     *RunListAction
}

func newListModel(items []ListItem, state *RunListState) listModel {
	m := listModel{
		items:    items,
		filtered: items,
	}
	if state != nil {
		m.cursor = state.Cursor
		m.filterText = state.FilterText
		m.showAll = state.ShowAll
		if m.filterText != "" {
			m.applyFilter()
		}
	}
	return m
}

func (m listModel) Init() tea.Cmd { return nil }

func (m listModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if m.filterMode {
			switch msg.String() {
			case "esc":
				m.filterMode = false
				m.filterText = ""
				m.filtered = m.items
				m.cursor = 0
			case "backspace":
				if len(m.filterText) > 0 {
					m.filterText = m.filterText[:len(m.filterText)-1]
					m.applyFilter()
				}
			case "enter":
				m.filterMode = false
				if m.cursor < len(m.filtered) {
					m.result = &RunListAction{
						Action: "view",
						Path:   m.filtered[m.cursor].Path,
					}
					return m, tea.Quit
				}
			default:
				if len(msg.String()) == 1 {
					m.filterText += msg.String()
					m.applyFilter()
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "ctrl+c":
			m.result = &RunListAction{Action: "quit"}
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
		case "g":
			m.cursor = 0
		case "G":
			m.cursor = len(m.filtered) - 1
		case "enter":
			if m.cursor < len(m.filtered) {
				m.result = &RunListAction{
					Action: "view",
					Path:   m.filtered[m.cursor].Path,
				}
				return m, tea.Quit
			}
		case "e":
			if m.cursor < len(m.filtered) {
				m.result = &RunListAction{
					Action: "edit",
					Path:   m.filtered[m.cursor].Path,
				}
				return m, tea.Quit
			}
		case "/":
			m.filterMode = true
			m.filterText = ""
		case "a":
			m.showAll = !m.showAll
		}
	}
	return m, nil
}

func (m listModel) View() string {
	var sb strings.Builder

	if m.filterMode {
		sb.WriteString(FilterPromptStyle.Render("/ ") + m.filterText + "_\n")
	}

	if len(m.filtered) == 0 {
		if m.filterMode {
			return sb.String()
		}
		return helpStyle.Render("No items found.")
	}

	visibleHeight := m.height - 3
	if visibleHeight < 1 {
		visibleHeight = 10
	}

	start := 0
	end := len(m.filtered)

	if len(m.filtered) > visibleHeight {
		start = m.cursor - visibleHeight/2
		if start < 0 {
			start = 0
		}
		end = start + visibleHeight
		if end > len(m.filtered) {
			end = len(m.filtered)
			start = end - visibleHeight
			if start < 0 {
				start = 0
			}
		}
	}

	for i := start; i < end; i++ {
		item := m.filtered[i]
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}

		idCol := util.TruncateVisible(item.ID, 14)
		idCol = util.PadVisible(idCol, 14)
		statusCol := util.PadVisible(StatusColor(item.Status).Render(item.Status), 14)
		title := item.Title

		maxTitleWidth := m.width - 34
		if maxTitleWidth > 0 {
			title = util.TruncateVisible(title, maxTitleWidth)
		}

		sb.WriteString(fmt.Sprintf("%s%s %s %s\n", cursor, IDStyle.Render(idCol), statusCol, title))
	}

	sb.WriteString("\n")
	sb.WriteString(helpStyle.Render("j/k navigate - enter view - e edit - / filter - a toggle all - q quit"))

	return sb.String()
}

func (m *listModel) applyFilter() {
	if m.filterText == "" {
		m.filtered = m.items
		return
	}

	lower := strings.ToLower(m.filterText)
	var filtered []ListItem
	for _, item := range m.items {
		if strings.Contains(strings.ToLower(item.ID), lower) ||
			strings.Contains(strings.ToLower(item.Title), lower) ||
			strings.Contains(strings.ToLower(item.Status), lower) {
			filtered = append(filtered, item)
		}
	}
	m.filtered = filtered
	m.cursor = 0
}

func (m listModel) state() *RunListState {
	return &RunListState{
		Cursor:     m.cursor,
		FilterText: m.filterText,
		ShowAll:    m.showAll,
	}
}

func RunList(items []ListItem, state *RunListState) *RunListAction {
	m := newListModel(items, state)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return &RunListAction{Action: "quit"}
	}
	if fm, ok := finalModel.(listModel); ok && fm.result != nil {
		return fm.result
	}
	return &RunListAction{Action: "quit"}
}

func RunListItemState(items []ListItem, state *RunListState) (*RunListAction, *RunListState) {
	m := newListModel(items, state)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return &RunListAction{Action: "quit"}, nil
	}
	if fm, ok := finalModel.(listModel); ok && fm.result != nil {
		return fm.result, fm.state()
	}
	return &RunListAction{Action: "quit"}, nil
}
