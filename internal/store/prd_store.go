package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/util"
)

type PRDStore struct {
	RootPath string
}

func NewPRDStore(rootPath string) *PRDStore {
	return &PRDStore{RootPath: rootPath}
}

func (s *PRDStore) LoadAll() ([]model.PRD, error) {
	dir := filepath.Join(s.RootPath, "prds")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var prds []model.PRD
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		if strings.EqualFold(entry.Name(), "README.md") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		fields, body, _ := util.ParseFrontmatter(string(content))
		prd := model.PRD{
			ID:      fields["id"],
			Title:   fields["title"],
			Status:  model.PRDStatus(fields["status"]),
			Type:    fields["type"],
			Project: fields["project"],
			Path:    path,
			Body:    body,
		}
		if prd.ID == "" {
			continue
		}

		prds = append(prds, prd)
	}

	sort.Slice(prds, func(i, j int) bool {
		return prds[i].ID < prds[j].ID
	})

	return prds, nil
}

func (s *PRDStore) LoadOne(id string) (*model.PRD, error) {
	prds, err := s.LoadAll()
	if err != nil {
		return nil, err
	}
	idUpper := strings.ToUpper(id)
	for _, p := range prds {
		if strings.ToUpper(p.ID) == idUpper {
			return &p, nil
		}
	}
	return nil, os.ErrNotExist
}

func (s *PRDStore) IssuesForPRD(prdID string) ([]model.Issue, error) {
	issueStore := NewIssueStore(s.RootPath)
	issues, err := issueStore.LoadAll(true)
	if err != nil {
		return nil, err
	}

	prdIDUpper := strings.ToUpper(prdID)
	var result []model.Issue
	for _, iss := range issues {
		if strings.ToUpper(iss.PRD) == prdIDUpper {
			result = append(result, iss)
		}
		if strings.Contains(strings.ToUpper(iss.Body), prdIDUpper) {
			found := false
			for _, r := range result {
				if r.ID == iss.ID {
					found = true
					break
				}
			}
			if !found {
				result = append(result, iss)
			}
		}
	}
	return result, nil
}
