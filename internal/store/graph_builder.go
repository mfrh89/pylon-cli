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

	prdStore := NewPRDStore(g.RootPath)
	prds, _ := prdStore.LoadAll()
	for _, prd := range prds {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    prd.ID,
			Label: prd.Title,
			Type:  model.GraphNodePRD,
		})
		if project != nil {
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  project.Key,
				To:    prd.ID,
				Label: "has",
			})
		}
	}

	issueStore := NewIssueStore(g.RootPath)
	issues, _ := issueStore.LoadAll(true)
	for _, iss := range issues {
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    iss.ID,
			Label: iss.Title,
			Type:  model.GraphNodeIssue,
		})

		if iss.PRD != "" {
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  iss.PRD,
				To:    iss.ID,
				Label: "derives",
			})
		} else if project != nil {
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  project.Key,
				To:    iss.ID,
				Label: "has",
			})
		}
	}

	memStore := NewMemoryStore(g.RootPath)
	memories, _ := memStore.LoadAll()
	for _, mem := range memories {
		memID := mem.Date + "-" + slug(mem.Title)
		graph.Nodes = append(graph.Nodes, model.GraphNode{
			ID:    memID,
			Label: mem.Title,
			Type:  model.GraphNodeMemory,
		})

		if project != nil {
			graph.Edges = append(graph.Edges, model.GraphEdge{
				From:  project.Key,
				To:    memID,
				Label: string(mem.Kind),
			})
		}

		for _, iss := range issues {
			if strings.Contains(strings.ToUpper(mem.Body), strings.ToUpper(iss.ID)) {
				graph.Edges = append(graph.Edges, model.GraphEdge{
					From:  memID,
					To:    iss.ID,
					Label: "references",
				})
			}
		}
		for _, prd := range prds {
			if strings.Contains(strings.ToUpper(mem.Body), strings.ToUpper(prd.ID)) {
				graph.Edges = append(graph.Edges, model.GraphEdge{
					From:  memID,
					To:    prd.ID,
					Label: "references",
				})
			}
		}
	}

	return graph, nil
}

func slug(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}
