// Package menu implements the interactive front-ends: the walker (GUI)
// popup flow and the fzf (terminal) flow. Both are thin pipes over the
// rendered binding lines.
package menu

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/polidog/keybinds-search/internal/binding"
	"github.com/polidog/keybinds-search/internal/cache"
	"github.com/polidog/keybinds-search/internal/history"
)

const (
	aiEntry      = "🤖 AI に質問する…"
	historyEntry = "🕘 AI 質問の履歴"
)

// RunFzf shows the bindings in fzf (display-only fuzzy search).
func RunFzf() error {
	lines, err := renderLines()
	if err != nil {
		return err
	}
	cmd := exec.Command("fzf", "--no-sort", "--layout=reverse", "--prompt", "keybinds> ")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return ignoreCancel(cmd.Run())
}

// RunWalker shows the bindings in walker with extra entries for asking the
// AI and browsing past questions.
func RunWalker() error {
	lines, err := renderLines()
	if err != nil {
		return err
	}
	entries := []string{aiEntry}
	if hasHistory() {
		entries = append(entries, historyEntry)
	}
	entries = append(entries, lines...)

	sel, err := runPicker(strings.Join(entries, "\n"), "--dmenu", "-p", "Keybinds")
	if err != nil {
		return err
	}
	switch strings.TrimSpace(sel) {
	case aiEntry:
		return askFlow()
	case historyEntry:
		return historyFlow()
	}
	return nil
}

// askFlow prompts for a question in walker's input-only mode, then shows
// the answer in a terminal window (which runs `kb ask` itself).
func askFlow() error {
	question, err := runPicker("", "--dmenu", "-I", "-p", "キーバインドについて質問…")
	if err != nil {
		return err
	}
	question = strings.TrimSpace(question)
	if question == "" {
		return nil
	}
	return openTerminal("ask", question)
}

// historyFlow lists past questions in walker; selecting one re-displays the
// stored answer instantly (no API call).
func historyFlow() error {
	entries, err := history.List()
	if err != nil || len(entries) == 0 {
		return err
	}
	lines := make([]string, 0, len(entries))
	for i, e := range entries {
		lines = append(lines, fmt.Sprintf("%3d) %s  — %s",
			i+1, e.Question, e.Time.Format("01/02 15:04")))
	}
	sel, err := runPicker(strings.Join(lines, "\n"), "--dmenu", "-p", "AI 質問の履歴")
	if err != nil {
		return err
	}
	sel = strings.TrimSpace(sel)
	idx, _, ok := strings.Cut(sel, ")")
	if !ok {
		return nil
	}
	if _, err := strconv.Atoi(strings.TrimSpace(idx)); err != nil {
		return nil
	}
	return openTerminal("history", "show", strings.TrimSpace(idx))
}

func hasHistory() bool {
	entries, err := history.List()
	return err == nil && len(entries) > 0
}

func renderLines() ([]string, error) {
	bindings, err := cache.Get(false)
	if err != nil {
		return nil, err
	}
	return binding.RenderLines(bindings), nil
}

// runPicker runs walker in dmenu mode and returns the selected/typed line.
func runPicker(input string, args ...string) (string, error) {
	cmd := exec.Command("walker", args...)
	cmd.Stdin = strings.NewReader(input)
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := ignoreCancel(cmd.Run()); err != nil {
		return "", err
	}
	return out.String(), nil
}

// openTerminal opens a terminal window running `kb <args...>` so output is
// readable from the walker (GUI) flow. Closes on any keypress.
func openTerminal(kbArgs ...string) error {
	self, err := os.Executable()
	if err != nil {
		self = "kb"
	}
	quoted := make([]string, 0, len(kbArgs))
	for _, a := range kbArgs {
		quoted = append(quoted, strconv.Quote(a))
	}
	script := fmt.Sprintf(
		"%s %s; printf '\\n\\033[2m[何かキーを押すと閉じます]\\033[0m'; read -n1 -s",
		self, strings.Join(quoted, " "))
	return exec.Command("xdg-terminal-exec", "--", "bash", "-lc", script).Start()
}

// ignoreCancel maps picker cancellation exit codes (1/130) to nil.
func ignoreCancel(err error) error {
	if ee, ok := err.(*exec.ExitError); ok && (ee.ExitCode() == 1 || ee.ExitCode() == 130) {
		return nil
	}
	return err
}
