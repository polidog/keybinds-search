// Package plugin runs user-provided executables (~/.config/kb/plugins/*)
// as keybinding sources. Any language works — the contract is:
//
//	<plugin> extract   (required) print a JSON array of bindings to stdout:
//	                   [{"source","context","keys":[...],"action","desc","origin"}]
//	<plugin> watch     (optional) print newline-separated file/dir paths;
//	                   their modification invalidates kb's cache. If absent
//	                   or failing, only the plugin file itself is watched.
package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/polidog/keybinds-search/internal/binding"
)

const (
	extractTimeout = 30 * time.Second
	watchTimeout   = 2 * time.Second
)

// Source runs one plugin executable.
type Source struct {
	path string
}

func New(path string) Source { return Source{path: path} }

func (s Source) Name() string {
	return "plugin:" + filepath.Base(s.path)
}

func (s Source) WatchPaths() []string {
	paths := []string{s.path}
	ctx, cancel := context.WithTimeout(context.Background(), watchTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.path, "watch").Output()
	if err != nil {
		return paths
	}
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			paths = append(paths, line)
		}
	}
	return paths
}

func (s Source) Extract() ([]binding.Binding, error) {
	ctx, cancel := context.WithTimeout(context.Background(), extractTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.path, "extract").Output()
	if err != nil {
		return nil, fmt.Errorf("%s extract: %w", s.path, err)
	}
	var bindings []binding.Binding
	if err := json.Unmarshal(out, &bindings); err != nil {
		return nil, fmt.Errorf("%s: invalid JSON: %w", s.path, err)
	}
	fallback := filepath.Base(s.path)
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
