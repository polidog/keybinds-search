// Package jsonfile reads static keybinding definitions from user-owned
// JSON files (~/.config/kb/bindings.d/*.json). Each file holds an array of
// bindings in the unified schema — the zero-code way to add custom
// keybindings to kb.
package jsonfile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/polidog/keybinds-search/internal/binding"
)

// Source reads one bindings.d JSON file.
type Source struct {
	path string
}

func New(path string) Source { return Source{path: path} }

func (s Source) Name() string {
	return "json:" + filepath.Base(s.path)
}

func (s Source) WatchPaths() []string { return []string{s.path} }

func (s Source) Extract() ([]binding.Binding, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	var bindings []binding.Binding
	if err := json.Unmarshal(data, &bindings); err != nil {
		return nil, fmt.Errorf("%s: %w", s.path, err)
	}
	fallback := strings.TrimSuffix(filepath.Base(s.path), ".json")
	for i := range bindings {
		if bindings[i].Source == "" {
			bindings[i].Source = fallback
		}
		if bindings[i].Origin == "" {
			bindings[i].Origin = s.path
		}
	}
	return bindings, nil
}
