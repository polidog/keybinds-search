// Package cache persists extraction results (JSON at ~/.cache/kb/binds.json)
// so the popup path is instant. Entries are invalidated by a fingerprint of
// every source's watch paths, so a config edit — including plugin-watched
// files — triggers automatic re-extraction.
package cache

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/polidog/keybinds-search/internal/binding"
	"github.com/polidog/keybinds-search/internal/source"
)

type cacheFile struct {
	Fingerprint string            `json:"fingerprint"`
	Bindings    []binding.Binding `json:"bindings"`
}

func path() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "kb", "binds.json")
}

// fingerprint hashes the mtime+size of every watched file. Watch paths may
// be directories, which are walked recursively (hidden entries skipped).
func fingerprint(sources []source.Source) string {
	h := sha256.New()
	stat := func(p string) {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			fmt.Fprintf(h, "%s|%d|%d\n", p, info.ModTime().UnixNano(), info.Size())
		}
	}
	for _, s := range sources {
		fmt.Fprintf(h, "source:%s\n", s.Name())
		for _, p := range s.WatchPaths() {
			info, err := os.Stat(p)
			if err != nil {
				continue
			}
			if !info.IsDir() {
				stat(p)
				continue
			}
			filepath.WalkDir(p, func(sub string, d fs.DirEntry, err error) error {
				if err != nil {
					return nil
				}
				if d.IsDir() {
					if strings.HasPrefix(d.Name(), ".") && sub != p {
						return filepath.SkipDir
					}
					return nil
				}
				stat(sub)
				return nil
			})
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func load(fp string) ([]binding.Binding, bool) {
	data, err := os.ReadFile(path())
	if err != nil {
		return nil, false
	}
	var c cacheFile
	if json.Unmarshal(data, &c) != nil || c.Fingerprint != fp {
		return nil, false
	}
	return c.Bindings, true
}

func save(fp string, bindings []binding.Binding) error {
	p := path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(cacheFile{Fingerprint: fp, Bindings: bindings})
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// Get returns cached bindings when fresh, otherwise re-extracts from all
// sources. A source that fails is skipped with a warning on stderr.
func Get(force bool) ([]binding.Binding, error) {
	sources := source.All()
	fp := fingerprint(sources)
	if !force {
		if b, ok := load(fp); ok {
			return b, nil
		}
	}
	var all []binding.Binding
	for _, s := range sources {
		bindings, err := s.Extract()
		if err != nil {
			fmt.Fprintf(os.Stderr, "kb: %s: %v\n", s.Name(), err)
			continue
		}
		all = append(all, bindings...)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no bindings extracted from any source")
	}
	if err := save(fp, all); err != nil {
		fmt.Fprintf(os.Stderr, "kb: cache write: %v\n", err)
	}
	return all, nil
}

// Sources reports each active source and how many bindings it yields
// (extraction runs live; used by `kb sources`).
func Sources() []string {
	var out []string
	for _, s := range source.All() {
		bindings, err := s.Extract()
		switch {
		case err != nil:
			out = append(out, fmt.Sprintf("%-24s ERROR: %v", s.Name(), err))
		case bindings == nil:
			out = append(out, fmt.Sprintf("%-24s (not installed, skipped)", s.Name()))
		default:
			out = append(out, fmt.Sprintf("%-24s %d bindings", s.Name(), len(bindings)))
		}
	}
	return out
}
