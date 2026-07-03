// Package herdr extracts keybindings from herdr (https://herdr.dev).
//
// herdr has no runtime API to dump effective keybindings, so we merge a
// built-in table of its documented defaults with the user's config.toml
// overrides ([keys] section). Update the defaults table when herdr changes
// its documented keymap.
package herdr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/polidog/keybinds-search/internal/binding"
)

type defaultBind struct {
	action string
	keys   []string
	ctx    string
	desc   string
}

// Documented defaults as of herdr docs (https://herdr.dev/docs/configuration/).
var defaults = []defaultBind{
	{"prefix", []string{"ctrl+b"}, "global", "Prefix key (start of all prefix bindings)"},
	{"detach", []string{"prefix+q"}, "global", "Detach from session"},
	{"workspace_picker", []string{"prefix+w"}, "global", "Open workspace picker"},
	{"goto", []string{"prefix+g"}, "global", "Open goto picker"},
	{"new_workspace", []string{"prefix+shift+n"}, "global", "Create new workspace"},
	{"new_worktree", []string{"prefix+shift+g"}, "global", "Create new git worktree"},
	{"rename_workspace", []string{"prefix+shift+w"}, "global", "Rename workspace"},
	{"close_workspace", []string{"prefix+shift+d"}, "global", "Close workspace"},
	{"new_tab", []string{"prefix+c"}, "global", "Create new tab"},
	{"previous_tab", []string{"prefix+p"}, "global", "Go to previous tab"},
	{"next_tab", []string{"prefix+n"}, "global", "Go to next tab"},
	{"switch_tab", []string{"prefix+1..9"}, "global", "Switch to tab by number"},
	{"rename_tab", []string{"prefix+shift+t"}, "global", "Rename tab"},
	{"close_tab", []string{"prefix+shift+x"}, "global", "Close tab"},
	{"copy_mode", []string{"prefix+["}, "global", "Enter copy mode"},
	{"focus_pane_left", []string{"prefix+h"}, "global", "Focus pane left"},
	{"focus_pane_down", []string{"prefix+j"}, "global", "Focus pane down"},
	{"focus_pane_up", []string{"prefix+k"}, "global", "Focus pane up"},
	{"focus_pane_right", []string{"prefix+l"}, "global", "Focus pane right"},
	{"swap_pane_left", []string{"prefix+shift+h"}, "global", "Swap pane left"},
	{"swap_pane_down", []string{"prefix+shift+j"}, "global", "Swap pane down"},
	{"swap_pane_up", []string{"prefix+shift+k"}, "global", "Swap pane up"},
	{"swap_pane_right", []string{"prefix+shift+l"}, "global", "Swap pane right"},
	{"cycle_pane_next", []string{"prefix+tab"}, "global", "Cycle to next pane"},
	{"cycle_pane_previous", []string{"prefix+shift+tab"}, "global", "Cycle to previous pane"},
	{"split_vertical", []string{"prefix+v"}, "global", "Split pane vertically"},
	{"split_horizontal", []string{"prefix+minus"}, "global", "Split pane horizontally"},
	{"close_pane", []string{"prefix+x"}, "global", "Close pane"},
	{"zoom", []string{"prefix+z"}, "global", "Toggle pane zoom"},
	{"resize_mode", []string{"prefix+r"}, "global", "Enter resize mode"},
	{"toggle_sidebar", []string{"prefix+b"}, "global", "Toggle sidebar"},
	{"remote_image_paste", []string{"ctrl+v"}, "global", "Paste image to remote session"},
	{"navigate_workspace_up", []string{"up"}, "navigate", "Navigate mode: workspace up"},
	{"navigate_workspace_down", []string{"down"}, "navigate", "Navigate mode: workspace down"},
	{"navigate_pane_left", []string{"h"}, "navigate", "Navigate mode: pane left"},
	{"navigate_pane_down", []string{"j"}, "navigate", "Navigate mode: pane down"},
	{"navigate_pane_up", []string{"k"}, "navigate", "Navigate mode: pane up"},
	{"navigate_pane_right", []string{"l"}, "navigate", "Navigate mode: pane right"},
}

// Optional actions that have no default but users may bind.
var optionalDescs = map[string]string{
	"previous_workspace": "Go to previous workspace",
	"next_workspace":     "Go to next workspace",
	"switch_workspace":   "Switch to workspace by number",
	"open_worktree":      "Open git worktree",
	"remove_worktree":    "Remove git worktree",
	"focus_agent":        "Focus agent pane by number",
	"last_pane":          "Go to last focused pane",
}

// ConfigPath returns the herdr user config location.
func ConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "herdr", "config.toml")
}

// Source is the built-in herdr adapter.
type Source struct{}

func (Source) Name() string { return "herdr" }

func (Source) WatchPaths() []string { return []string{ConfigPath()} }

// Extract merges the built-in defaults with the user's config.toml.
// Returns (nil, nil) when herdr is not installed.
func (Source) Extract() ([]binding.Binding, error) {
	if !installed() {
		return nil, nil
	}
	return extract()
}

func installed() bool {
	if _, err := exec.LookPath("herdr"); err == nil {
		return true
	}
	_, err := os.Stat(ConfigPath())
	return err == nil
}

type rawConfig struct {
	Keys map[string]any `toml:"keys"`
}

func extract() ([]binding.Binding, error) {
	cfgPath := ConfigPath()
	overrides := map[string][]string{}
	var commands []binding.Binding

	if data, err := os.ReadFile(cfgPath); err == nil {
		var raw rawConfig
		if err := toml.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("parse %s: %w", cfgPath, err)
		}
		for name, val := range raw.Keys {
			if name == "command" {
				commands = append(commands, customCommands(val, cfgPath)...)
				continue
			}
			overrides[name] = toStringSlice(val)
		}
	}

	var out []binding.Binding
	seen := map[string]bool{}
	for _, d := range defaults {
		keys, origin := d.keys, "default"
		if ov, ok := overrides[d.action]; ok {
			keys, origin = ov, cfgPath
		}
		seen[d.action] = true
		out = append(out, binding.Binding{
			Source: "herdr", Context: d.ctx, Keys: keys,
			Action: d.action, Desc: d.desc, Origin: origin,
		})
	}
	// user-bound actions that have no default assignment
	for name, keys := range overrides {
		if seen[name] {
			continue
		}
		desc := optionalDescs[name]
		if desc == "" {
			desc = name
		}
		out = append(out, binding.Binding{
			Source: "herdr", Context: "global", Keys: keys,
			Action: name, Desc: desc, Origin: cfgPath,
		})
	}
	return append(out, commands...), nil
}

// customCommands parses [[keys.command]] entries (custom shell commands).
func customCommands(val any, cfgPath string) []binding.Binding {
	items, ok := val.([]map[string]any)
	if !ok {
		anyItems, ok2 := val.([]any)
		if !ok2 {
			return nil
		}
		for _, it := range anyItems {
			if m, ok := it.(map[string]any); ok {
				items = append(items, m)
			}
		}
	}
	var out []binding.Binding
	for _, m := range items {
		key, _ := m["key"].(string)
		cmd, _ := m["command"].(string)
		desc, _ := m["description"].(string)
		if desc == "" {
			desc = cmd
		}
		if key == "" {
			continue
		}
		out = append(out, binding.Binding{
			Source: "herdr", Context: "global", Keys: []string{key},
			Action: cmd, Desc: desc, Origin: cfgPath,
		})
	}
	return out
}

func toStringSlice(val any) []string {
	switch v := val.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
