// Package lazyvim extracts keymaps from the user's Neovim (LazyVim) setup
// by booting a headless Neovim and dumping every keymap that has a
// description (which-key descriptions included).
package lazyvim

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/polidog/keybinds-search/internal/binding"
)

//go:embed dump_keymaps.lua
var dumpKeymapsLua string

type nvimKeymap struct {
	Mode string `json:"mode"`
	Lhs  string `json:"lhs"`
	Desc string `json:"desc"`
	Rhs  string `json:"rhs"`
}

// ConfigDir returns the Neovim user config location.
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "nvim")
}

// Source is the built-in Neovim/LazyVim adapter.
type Source struct{}

func (Source) Name() string { return "lazyvim" }

func (Source) WatchPaths() []string { return []string{ConfigDir()} }

// Extract boots a headless Neovim, which loads the user's full config
// (LazyVim included), and dumps every keymap that has a description.
// Returns (nil, nil) when nvim is not installed.
func (Source) Extract() ([]binding.Binding, error) {
	if _, err := exec.LookPath("nvim"); err != nil {
		return nil, nil
	}
	tmp, err := os.CreateTemp("", "kb-dump-*.lua")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(dumpKeymapsLua); err != nil {
		return nil, err
	}
	tmp.Close()

	cmd := exec.Command("nvim", "--headless",
		"-c", "luafile "+tmp.Name(), "-c", "qa!")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("nvim headless dump: %w", err)
	}

	var maps []nvimKeymap
	if err := json.Unmarshal(out, &maps); err != nil {
		return nil, fmt.Errorf("parse nvim dump: %w", err)
	}

	bindings := make([]binding.Binding, 0, len(maps))
	for _, m := range maps {
		bindings = append(bindings, binding.Binding{
			Source:  "lazyvim",
			Context: m.Mode,
			Keys:    []string{m.Lhs},
			Action:  m.Rhs,
			Desc:    m.Desc,
			Origin:  ConfigDir(),
		})
	}
	return bindings, nil
}
