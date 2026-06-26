package store

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mfrh89/pylon-cli/internal/model"
)

type DocumentStore struct {
	RootPath string
}

func NewDocumentStore(rootPath string) *DocumentStore {
	return &DocumentStore{RootPath: rootPath}
}

var managedDirs = map[string]bool{
	"issues":  true,
	"prds":    true,
	"memory":  true,
	".index":  true,
}

var managedFiles = map[string]bool{
	"AGENTS.md":        true,
	"map.md":           true,
	"constitution.md":  true,
}

func (s *DocumentStore) LoadAll() ([]model.Document, error) {
	var docs []model.Document

	err := filepath.WalkDir(s.RootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			name := filepath.Base(path)
			if name == ".git" || managedDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(path, ".md") {
			return nil
		}

		name := filepath.Base(path)
		if managedFiles[name] {
			return nil
		}

		info, _ := d.Info()
		docs = append(docs, model.Document{
			Title:   name,
			Path:    path,
			Kind:     "doc",
			Updated: info.ModTime().Format("2006-01-02"),
		})
		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Slice(docs, func(i, j int) bool {
		return docs[i].Path < docs[j].Path
	})

	return docs, nil
}
