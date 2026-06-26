package ui

import (
	"fmt"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
)

func RenderGraph(g *model.GraphModel) string {
	if g == nil || len(g.Nodes) == 0 {
		return "No artifacts found."
	}

	adjacency := make(map[string][]string)
	for _, edge := range g.Edges {
		adjacency[edge.From] = append(adjacency[edge.From], edge.To)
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
		renderNode(&sb, g, adjacency, root, "", true, visited)
	}
	return sb.String()
}

func renderNode(sb *strings.Builder, g *model.GraphModel, adjacency map[string][]string, nodeID, prefix string, isLast bool, visited map[string]bool) {
	if visited[nodeID] {
		return
	}
	visited[nodeID] = true

	node := findNode(g, nodeID)
	if node == nil {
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

	children := adjacency[nodeID]
	for i, child := range children {
		childPrefix := prefix
		if !isLast {
			childPrefix += "│   "
		} else {
			childPrefix += "    "
		}
		renderNode(sb, g, adjacency, child, childPrefix, i == len(children)-1, visited)
	}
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
