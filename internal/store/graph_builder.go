package store

import (
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
)

type GraphBuilder struct {
	RootPath string
}

func NewGraphBuilder(rootPath string) *GraphBuilder {
	return &GraphBuilder{RootPath: rootPath}
}

func (g *GraphBuilder) Build() (*model.GraphModel, error) {
	graph := &model.GraphModel{}

	projectStore := NewProjectStore(g.RootPath)
	project, _ := projectStore.Load()
	if project != nil {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    project.Key,
			Label: project.Name,
			Type:  model.GraphNodeProject,
		})
	}

	prdFolderID := project.Key + "-prds"
	issueFolderID := project.Key + "-issues"
	memFolderID := project.Key + "-memory"

	if project != nil {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    prdFolderID,
			Label: "PRDs",
			Type:  model.GraphNodePRD,
		})
		graph.Edges = append(graph.Edges, model.GraphEdge{
			From:  project.Key,
			To:    prdFolderID,
			Label: "",
		})

		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    issueFolderID,
			Label: "Issues",
			Type:  model.GraphNodeIssue,
		})
		graph.Edges = append(graph.Edges, model.GraphEdge{
			From:  project.Key,
			To:    issueFolderID,
			Label: "",
		})

		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    memFolderID,
			Label: "Memory",
			Type:  model.GraphNodeMemory,
		})
		graph.Edges = append(graph.Edges, model.GraphEdge{
			From:  project.Key,
			To:    memFolderID,
			Label: "",
		})
	}

	prdStore := NewPRDStore(g.RootPath)
	prds, _ := prdStore.LoadAll()
	for _, prd := range prds {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:     prd.ID,
			Label:  prd.ID + " " + prd.Title,
			Type:   model.GraphNodePRD,
			Status: string(prd.Status),
			Path:   prd.Path,
		})
		graph.Edges = append(graph.Edges, model.GraphEdge{
			From:  prdFolderID,
			To:    prd.ID,
			Label: "",
		})
	}

	issueStore := NewIssueStore(g.RootPath)
	issues, _ := issueStore.LoadAll(true)
	issuesWithPRD := make(map[string]bool)
	for _, iss := range issues {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:     iss.ID,
			Label:  iss.ID + " " + iss.Title,
			Type:   model.GraphNodeIssue,
			Status: string(iss.Status),
			Path:   iss.Path,
		})

		if iss.PRD != "" {
			issuesWithPRD[iss.ID] = true
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  iss.PRD,
				To:    iss.ID,
				Label: "",
			})
		}
	}

	standaloneIssues := make(map[string]bool)
	for _, iss := range issues {
		if !issuesWithPRD[iss.ID] {
			standaloneIssues[iss.ID] = true
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  issueFolderID,
				To:    iss.ID,
				Label: "",
			})
		}
	}

	memStore := NewMemoryStore(g.RootPath)
	memories, _ := memStore.LoadAll()
	for _, mem := range memories {
		date := mem.Date
		if len(date) > 10 {
			date = date[:10]
		}
		memID := date + "-" + slug(mem.Title)
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:     memID,
			Label:  date + " " + mem.Title,
			Type:   model.GraphNodeMemory,
			Status: "",
			Path:   mem.Path,
		})

		graph.Edges = append(graph.Edges, model.GraphEdge{
			From:  memFolderID,
			To:    memID,
			Label: "",
		})
	}

	return graph, nil
}

func slug(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}
