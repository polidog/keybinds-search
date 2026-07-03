// Package source defines the keybinding-source abstraction and discovers
// all active sources: built-ins (herdr, lazyvim), user plugins
// (~/.config/kb/plugins/*), and static JSON files
// (~/.config/kb/bindings.d/*.json).
package source

import (
	"os"
	"path/filepath"

	"github.com/polidog/keybinds-search/internal/binding"
)

// Source extracts keybindings from one tool.
type Source interface {
	// Name identifies the source in logs and `kb sources`.
	Name() string
	// WatchPaths returns files or directories whose modification
	// invalidates the cache. Directories are walked recursively
	// (hidden entries skipped).
	WatchPaths() []string
	// Extract returns the bindings. (nil, nil) means the tool is not
	// installed and the source is silently skipped.
	Extract() ([]binding.Binding, error)
}

// ConfigDir returns kb's user config directory (~/.config/kb).
func ConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "kb")
}
