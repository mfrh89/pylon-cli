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

func (s *DocumentStore) LoadAll() ([]model.Document, error) {
	notesDir := filepath.Join(s.RootPath, "notes")
	entries, err := os.ReadDir(notesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var docs []model.Document
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), "README.md") {
			continue
		}

		path := filepath.Join(notesDir, entry.Name())

		if entry.IsDir() {
			s.loadDir(path, entry.Name(), &docs)
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		info, _ := entry.Info()
		docs = append(docs, model.Document{
			Title:   strings.TrimSuffix(entry.Name(), ".md"),
			Path:    path,
			Kind:    "note",
			Updated: info.ModTime().Format("2006-01-02"),
		})
	}

	sort.Slice(docs, func(i, j int) bool {
		return docs[i].Path < docs[j].Path
	})

	return docs, nil
}

func (s *DocumentStore) loadDir(dirPath, prefix string, docs *[]model.Document) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), "README.md") {
			continue
		}

		path := filepath.Join(dirPath, entry.Name())

		if entry.IsDir() {
			s.loadDir(path, prefix+"/"+entry.Name(), docs)
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		info, _ := entry.Info()
		*docs = append(*docs, model.Document{
			Title:   prefix + "/" + strings.TrimSuffix(entry.Name(), ".md"),
			Path:    path,
			Kind:    "note",
			Updated: info.ModTime().Format("2006-01-02"),
		})
	}
}
