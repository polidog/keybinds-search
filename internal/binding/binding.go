// Package binding defines the unified keybinding schema shared by all
// source adapters, and its text rendering.
package binding

import (
	"fmt"
	"sort"
	"strings"
)

// Binding is the unified representation of a single keybinding,
// regardless of which tool it came from.
type Binding struct {
	Source  string   `json:"source"`  // "herdr" | "lazyvim"
	Context string   `json:"context"` // herdr: "global"/"navigate", lazyvim: mode (n/v/i/...)
	Keys    []string `json:"keys"`    // one or more key sequences bound to the action
	Action  string   `json:"action"`  // machine-ish action name (herdr action / nvim rhs)
	Desc    string   `json:"desc"`    // human-readable description (searched)
	Origin  string   `json:"origin"`  // where it is defined ("default" or file path)
}

// RenderLines formats bindings as fixed-width columns:
// SOURCE  MODE  KEYS  DESCRIPTION
func RenderLines(bindings []Binding) []string {
	sorted := make([]Binding, len(bindings))
	copy(sorted, bindings)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Source != sorted[j].Source {
			return sorted[i].Source < sorted[j].Source
		}
		if sorted[i].Context != sorted[j].Context {
			return sorted[i].Context < sorted[j].Context
		}
		return sorted[i].Desc < sorted[j].Desc
	})

	keyWidth := 0
	for _, b := range sorted {
		if w := len(displayKeys(b)); w > keyWidth {
			keyWidth = w
		}
	}
	if keyWidth > 34 {
		keyWidth = 34
	}

	lines := make([]string, 0, len(sorted))
	for _, b := range sorted {
		lines = append(lines, fmt.Sprintf("%-8s %-4s %-*s  %s",
			b.Source, contextLabel(b), keyWidth, displayKeys(b), b.Desc))
	}
	return lines
}

func displayKeys(b Binding) string {
	return strings.Join(b.Keys, " / ")
}

func contextLabel(b Binding) string {
	switch b.Context {
	case "global":
		return ""
	case "navigate":
		return "nav"
	}
	return b.Context
}
