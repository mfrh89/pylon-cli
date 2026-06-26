package store

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/util"
)

type ProjectStore struct {
	RootPath string
}

func NewProjectStore(rootPath string) *ProjectStore {
	return &ProjectStore{RootPath: rootPath}
}

func (s *ProjectStore) Load() (*model.Project, error) {
	agentsPath := filepath.Join(s.RootPath, "AGENTS.md")
	mapPath := filepath.Join(s.RootPath, "map.md")
	constitutionPath := filepath.Join(s.RootPath, "constitution.md")

	p := &model.Project{
		RootPath:          s.RootPath,
		AgentsPath:        agentsPath,
		MapPath:           mapPath,
		ConstitutionPath: constitutionPath,
	}

	if content, err := os.ReadFile(constitutionPath); err == nil {
		fields, _, _ := util.ParseFrontmatter(string(content))
		p.Name = fields["project"]
		p.Key = fields["key"]
		p.Goal = fields["goal"]
		p.Version = fields["version"]
		p.Updated = fields["updated"]
	}

	return p, nil
}

func (s *ProjectStore) ConstitutionBody() (string, error) {
	content, err := os.ReadFile(s.ConstitutionPath())
	if err != nil {
		return "", err
	}
	_, body, _ := util.ParseFrontmatter(string(content))
	return strings.TrimSpace(body), nil
}

func (s *ProjectStore) AgentsPath() string {
	return filepath.Join(s.RootPath, "AGENTS.md")
}

func (s *ProjectStore) MapPath() string {
	return filepath.Join(s.RootPath, "map.md")
}

func (s *ProjectStore) ConstitutionPath() string {
	return filepath.Join(s.RootPath, "constitution.md")
}

func (s *ProjectStore) IssuesDir() string {
	return filepath.Join(s.RootPath, "issues")
}

func (s *ProjectStore) PRDsDir() string {
	return filepath.Join(s.RootPath, "prds")
}

func (s *ProjectStore) MemoryDir() string {
	return filepath.Join(s.RootPath, "memory")
}

func (s *ProjectStore) DesignDir() string {
	return filepath.Join(s.RootPath, "design")
}
