package model

type Project struct {
	Name        string
	Key         string
	Goal        string
	Version     string
	Updated     string
	RootPath    string
	AgentsPath  string
	MapPath     string
	ConstitutionPath string
}

type IssueStatus string

const (
	IssueStatusTodo       IssueStatus = "todo"
	IssueStatusInProgress IssueStatus = "in-progress"
	IssueStatusDone       IssueStatus = "done"
	IssueStatusCancelled  IssueStatus = "cancelled"
)

type Issue struct {
	ID     string
	Title  string
	Status IssueStatus
	Type   string
	Project string
	PRD    string
	Path   string
	Body   string
}

type PRDStatus string

const (
	PRDStatusDraft     PRDStatus = "draft"
	PRDStatusActive    PRDStatus = "active"
	PRDStatusDone      PRDStatus = "done"
	PRDStatusCancelled PRDStatus = "cancelled"
)

type PRD struct {
	ID     string
	Title  string
	Status PRDStatus
	Type   string
	Project string
	Path   string
	Body   string
}

type MemoryKind string

const (
	MemoryKindDecision  MemoryKind = "decision"
	MemoryKindLearning  MemoryKind = "learning"
	MemoryKindReference MemoryKind = "reference"
)

type Memory struct {
	Type    string
	Kind    MemoryKind
	Date    string
	Title   string
	Project string
	Path    string
	Body    string
}

type Document struct {
	Title  string
	Path   string
	Kind   string
	Updated string
}

type GraphNodeType string

const (
	GraphNodeProject GraphNodeType = "project"
	GraphNodePRD     GraphNodeType = "prd"
	GraphNodeIssue   GraphNodeType = "issue"
	GraphNodeMemory  GraphNodeType = "memory"
)

type GraphNode struct {
	ID     string
	Label  string
	Type   GraphNodeType
	Status string
	Path   string
}

type GraphEdge struct {
	From  string
	To    string
	Label string
}

type GraphModel struct {
	Nodes []GraphNode
	Edges []GraphEdge
}
