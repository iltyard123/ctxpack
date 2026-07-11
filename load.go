package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadDir(dir string) ([]Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	snippets := make([]Snippet, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		snippet, err := loadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		snippets = append(snippets, snippet)
	}
	if len(snippets) == 0 {
		return nil, fmt.Errorf("no .json snippets in %s", dir)
	}
	return snippets, nil
}

func loadFile(path string) (Snippet, error) {
	f, err := os.Open(path)
	if err != nil {
		return Snippet{}, err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var s Snippet
	if err := dec.Decode(&s); err != nil {
		return Snippet{}, err
	}
	if strings.TrimSpace(s.ID) == "" {
		return Snippet{}, fmt.Errorf("id is required")
	}
	if strings.TrimSpace(s.Title) == "" {
		s.Title = s.ID
	}
	if strings.TrimSpace(s.Text) == "" {
		return Snippet{}, fmt.Errorf("text is required")
	}
	return s, nil
}
