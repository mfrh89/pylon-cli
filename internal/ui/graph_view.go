package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mfrh89/pylon-cli/internal/model"
)

type graphModel struct {
	graph         *model.GraphModel
	showDone      bool
	showCancelled bool
	width         int
	height        int
	cursor        int
	visibleNodes  []string
	action        *graphAction
	filterMode    bool
	filterText    string
}

type graphAction struct {
	action string
	path   string
}

func newGraphModel(g *model.GraphModel) graphModel {
	return graphModel{
		graph:         g,
		showDone:      false,
		showCancelled: false,
	}
}

func (m graphModel) Init() tea.Cmd { return nil }

func (m graphModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
				m.cursor = 0
				m.visibleNodes = nil
			case "backspace":
				if len(m.filterText) > 0 {
					m.filterText = m.filterText[:len(m.filterText)-1]
					m.cursor = 0
					m.visibleNodes = nil
				}
			case "enter":
				m.filterMode = false
				visible := m.getVisibleNodes()
				if m.cursor < len(visible) {
					nodeID := visible[m.cursor]
					node := findNode(m.graph, nodeID)
					if node != nil && node.Path != "" {
						m.action = &graphAction{action: "edit", path: node.Path}
						return m, tea.Quit
					}
				}
			default:
				if len(msg.String()) == 1 {
					m.filterText += msg.String()
					m.cursor = 0
					m.visibleNodes = nil
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "d":
			m.showDone = !m.showDone
			m.cursor = 0
			m.visibleNodes = nil
		case "c":
			m.showCancelled = !m.showCancelled
			m.cursor = 0
			m.visibleNodes = nil
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.getVisibleNodes())-1 {
				m.cursor++
			}
		case "home", "g":
			m.cursor = 0
		case "end", "G":
			visible := m.getVisibleNodes()
			if len(visible) > 0 {
				m.cursor = len(visible) - 1
			}
		case "e":
			visible := m.getVisibleNodes()
			if m.cursor < len(visible) {
				nodeID := visible[m.cursor]
				node := findNode(m.graph, nodeID)
				if node != nil && node.Path != "" {
					m.action = &graphAction{action: "edit", path: node.Path}
					return m, tea.Quit
				}
			}
		case "/":
			m.filterMode = true
			m.filterText = ""
		}
	}
	return m, nil
}

func (m *graphModel) getVisibleNodes() []string {
	if m.visibleNodes != nil {
		return m.visibleNodes
	}
	nodes := collectVisibleNodes(m.graph, m.showDone, m.showCancelled)
	if m.filterText != "" {
		lower := strings.ToLower(m.filterText)
		var filtered []string
		for _, id := range nodes {
			node := findNode(m.graph, id)
			if node != nil && strings.Contains(strings.ToLower(node.Label), lower) {
				filtered = append(filtered, id)
			}
		}
		nodes = filtered
	}
	m.visibleNodes = nodes
	return m.visibleNodes
}

func collectVisibleNodes(g *model.GraphModel, showDone, showCancelled bool) []string {
	if g == nil || len(g.Nodes) == 0 {
		return nil
	}

	adjacency := make(map[string][]model.GraphEdge)
	for _, edge := range g.Edges {
		adjacency[edge.From] = append(adjacency[edge.From], edge)
	}

	var roots []string
	hasParent := make(map[string]bool)
	for _, edge := range g.Edges {
		hasParent[edge.To] = true
	}
	for _, node := range g.Nodes {
		if !hasParent[node.ID] {
			roots = append(roots, node.ID)
		}
	}

	var result []string
	visited := make(map[string]bool)
	for _, root := range roots {
		collectNodes(g, adjacency, root, showDone, showCancelled, &result, visited)
	}
	return result
}

func collectNodes(g *model.GraphModel, adjacency map[string][]model.GraphEdge, nodeID string, showDone, showCancelled bool, result *[]string, visited map[string]bool) {
	if visited[nodeID] {
		return
	}
	visited[nodeID] = true

	node := findNode(g, nodeID)
	if node == nil {
		return
	}

	if !showDone && node.Status == "done" {
		visited[nodeID] = false
		return
	}
	if !showCancelled && node.Status == "cancelled" {
		visited[nodeID] = false
		return
	}

	*result = append(*result, nodeID)

	edges := adjacency[nodeID]
	for _, edge := range edges {
		childNode := findNode(g, edge.To)
		if childNode != nil {
			if !showDone && childNode.Status == "done" {
				continue
			}
			if !showCancelled && childNode.Status == "cancelled" {
				continue
			}
		}
		collectNodes(g, adjacency, edge.To, showDone, showCancelled, result, visited)
	}
}

func (m graphModel) View() string {
	var sb strings.Builder

	if m.filterMode {
		sb.WriteString(FilterPromptStyle.Render("/ ") + m.filterText + "_\n")
	}

	output := RenderGraphFiltered(m.graph, m.showDone, m.showCancelled)
	lines := strings.Split(output, "\n")

	visibleHeight := m.height - 2
	if visibleHeight < 1 {
		visibleHeight = 24
	}

	visible := m.getVisibleNodes()

	for i, line := range lines {
		if i < len(visible) && i == m.cursor {
			sb.WriteString("> " + line[2:] + "\n")
		} else {
			sb.WriteString(line + "\n")
		}
	}

	var status []string
	if m.showDone {
		status = append(status, helpStyle.Render("d: hide done"))
	} else {
		status = append(status, helpStyle.Render("d: show done"))
	}
	footer := helpStyle.Render("j/k select - e open - / filter - ") + strings.Join(status, " - ") + helpStyle.Render(" - q quit")

	return sb.String() + footer
}

func RenderGraphFiltered(g *model.GraphModel, showDone, showCancelled bool) string {
	if g == nil || len(g.Nodes) == 0 {
		return "No artifacts found."
	}

	adjacency := make(map[string][]model.GraphEdge)
	for _, edge := range g.Edges {
		adjacency[edge.From] = append(adjacency[edge.From], edge)
	}

	var roots []string
	hasParent := make(map[string]bool)
	for _, edge := range g.Edges {
		hasParent[edge.To] = true
	}
	for _, node := range g.Nodes {
		if !hasParent[node.ID] {
			roots = append(roots, node.ID)
		}
	}

	var sb strings.Builder
	visited := make(map[string]bool)
	for _, root := range roots {
		renderNodeFiltered(&sb, g, adjacency, root, "", true, visited, showDone, showCancelled)
	}
	return sb.String()
}

func renderNodeFiltered(sb *strings.Builder, g *model.GraphModel, adjacency map[string][]model.GraphEdge, nodeID, prefix string, isLast bool, visited map[string]bool, showDone, showCancelled bool) {
	if visited[nodeID] {
		return
	}
	visited[nodeID] = true

	node := findNode(g, nodeID)
	if node == nil {
		return
	}

	if !showDone && node.Status == "done" {
		visited[nodeID] = false
		return
	}
	if !showCancelled && node.Status == "cancelled" {
		visited[nodeID] = false
		return
	}

	connector := "├── "
	if isLast {
		connector = "└── "
	}

	if prefix == "" {
		sb.WriteString(fmt.Sprintf("%s %s\n", nodeIcon(node.Type), node.Label))
	} else {
		sb.WriteString(fmt.Sprintf("%s%s%s %s\n", prefix, connector, nodeIcon(node.Type), node.Label))
	}

	edges := adjacency[nodeID]
	visibleCount := 0
	for _, edge := range edges {
		childNode := findNode(g, edge.To)
		if childNode != nil {
			if !showDone && childNode.Status == "done" {
				continue
			}
			if !showCancelled && childNode.Status == "cancelled" {
				continue
			}
		}
		visibleCount++
	}

	visibleIdx := 0
	for _, edge := range edges {
		childNode := findNode(g, edge.To)
		if childNode != nil {
			if !showDone && childNode.Status == "done" {
				continue
			}
			if !showCancelled && childNode.Status == "cancelled" {
				continue
			}
		}

		childPrefix := prefix
		if !isLast {
			childPrefix += "│   "
		} else {
			childPrefix += "    "
		}
		childIsLast := visibleIdx == visibleCount-1
		renderNodeFiltered(sb, g, adjacency, edge.To, childPrefix, childIsLast, visited, showDone, showCancelled)
		visibleIdx++
	}
}

func RenderGraph(g *model.GraphModel) string {
	return RenderGraphFiltered(g, false, false)
}

func findNode(g *model.GraphModel, id string) *model.GraphNode {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return &g.Nodes[i]
		}
	}
	return nil
}

func nodeIcon(t model.GraphNodeType) string {
	switch t {
	case model.GraphNodeProject:
		return "📦"
	case model.GraphNodePRD:
		return "📋"
	case model.GraphNodeIssue:
		return "🔖"
	case model.GraphNodeMemory:
		return "🧠"
	default:
		return "•"
	}
}

func RunGraph(g *model.GraphModel) {
	m := newGraphModel(g)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return
	}
	if fm, ok := finalModel.(graphModel); ok && fm.action != nil && fm.action.action == "edit" {
		openInEditor(fm.action.path)
	}
}

func openInEditor(path string) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		for _, candidate := range []string{"nvim", "micro", "nano", "vi"} {
			if _, err := exec.LookPath(candidate); err == nil {
				editor = candidate
				break
			}
		}
	}
	if editor == "" {
		fmt.Fprintf(os.Stderr, "No editor found (set $EDITOR)\n")
		return
	}

	fmt.Print("\033[2J\033[H")

	tty, err := os.Open("/dev/tty")
	if err == nil {
		defer tty.Close()
	}

	cmd := exec.Command(editor, path)
	cmd.Stdin = tty
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}
