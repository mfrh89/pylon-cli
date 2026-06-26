package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/util"
)

type IssueStore struct {
	RootPath string
}

func NewIssueStore(rootPath string) *IssueStore {
	return &IssueStore{RootPath: rootPath}
}

func (s *IssueStore) LoadAll(includeDone bool) ([]model.Issue, error) {
	dir := filepath.Join(s.RootPath, "issues")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var issues []model.Issue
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
		issue := model.Issue{
			ID:      fields["id"],
			Title:   fields["title"],
			Status:  model.IssueStatus(fields["status"]),
			Type:    fields["type"],
			Project: fields["project"],
			PRD:     fields["prd"],
			Path:    path,
			Body:    body,
		}
		if issue.ID == "" {
			continue
		}

		if !includeDone && (issue.Status == model.IssueStatusDone || issue.Status == model.IssueStatusCancelled) {
			continue
		}

		issues = append(issues, issue)
	}

	sort.Slice(issues, func(i, j int) bool {
		return issues[i].ID < issues[j].ID
	})

	return issues, nil
}

func (s *IssueStore) LoadOne(id string) (*model.Issue, error) {
	issues, err := s.LoadAll(true)
	if err != nil {
		return nil, err
	}
	idUpper := strings.ToUpper(id)
	for _, iss := range issues {
		if strings.ToUpper(iss.ID) == idUpper {
			return &iss, nil
		}
	}
	return nil, os.ErrNotExist
}

func (s *IssueStore) NextID(key string) (string, int) {
	issues, _ := s.LoadAll(true)
	maxNum := 0
	for _, iss := range issues {
		parts := strings.SplitN(iss.ID, "-", 2)
		if len(parts) == 2 {
			var num int
			fmt.Sscanf(parts[1], "%d", &num)
			if num > maxNum {
				maxNum = num
			}
		}
	}
	next := maxNum + 1
	return fmt.Sprintf("%s-%d", key, next), next
}
