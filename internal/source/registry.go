package source

import (
	"os"
	"path/filepath"

	"github.com/polidog/keybinds-search/internal/source/herdr"
	"github.com/polidog/keybinds-search/internal/source/jsonfile"
	"github.com/polidog/keybinds-search/internal/source/lazyvim"
	"github.com/polidog/keybinds-search/internal/source/plugin"
)

// All returns every active source: built-ins first, then static JSON
// files, then user plugins.
func All() []Source {
	sources := []Source{
		herdr.Source{},
		lazyvim.Source{},
	}
	for _, f := range listFiles(filepath.Join(ConfigDir(), "bindings.d"), ".json") {
		sources = append(sources, jsonfile.New(f))
	}
	for _, f := range listExecutables(filepath.Join(ConfigDir(), "plugins")) {
		sources = append(sources, plugin.New(f))
	}
	return sources
}

func listFiles(dir, ext string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ext {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	return out
}

func listExecutables(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Mode()&0o111 == 0 {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	return out
}
