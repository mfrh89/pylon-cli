package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
	"github.com/mfrh89/pylon-cli/internal/util"
)

type MemoryStore struct {
	RootPath string
}

func NewMemoryStore(rootPath string) *MemoryStore {
	return &MemoryStore{RootPath: rootPath}
}

func (s *MemoryStore) LoadAll() ([]model.Memory, error) {
	dir := filepath.Join(s.RootPath, "memory")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var memories []model.Memory
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		fields, body, _ := util.ParseFrontmatter(string(content))
		mem := model.Memory{
			Type:    fields["type"],
			Kind:    model.MemoryKind(fields["kind"]),
			Date:    fields["date"],
			Title:   fields["title"],
			Project: fields["project"],
			Path:    path,
			Body:    body,
		}
		if mem.Title == "" {
			continue
		}

		memories = append(memories, mem)
	}

	sort.Slice(memories, func(i, j int) bool {
		return memories[i].Date > memories[j].Date
	})

	return memories, nil
}
