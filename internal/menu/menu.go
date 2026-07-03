// Package menu implements the interactive front-ends: the GUI popup flow
// (walker on Linux, choose/osascript on macOS, or a custom picker via
// KB_PICKER) and the fzf terminal flow. All are thin pipes over the
// rendered binding lines.
package menu

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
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

// picker is a dmenu-style list selector.
type picker struct {
	kind string // "walker" | "choose" | "custom"
}

// findPicker resolves the GUI picker: KB_PICKER override first, then the
// platform default. nil means no GUI picker is available.
func findPicker() *picker {
	if os.Getenv("KB_PICKER") != "" {
		return &picker{kind: "custom"}
	}
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("choose"); err == nil {
			return &picker{kind: "choose"}
		}
		return nil
	}
	if _, err := exec.LookPath("walker"); err == nil {
		return &picker{kind: "walker"}
	}
	return nil
}

func (p *picker) argv(prompt string) []string {
	switch p.kind {
	case "walker":
		return []string{"walker", "--dmenu", "-p", prompt}
	case "choose":
		return []string{"choose"}
	default: // custom: shell command reading lines on stdin, printing selection
		return []string{"sh", "-c", os.Getenv("KB_PICKER")}
	}
}

// Run shows the bindings in the GUI picker with extra entries for asking
// the AI and browsing past questions. Without a picker it falls back to
// opening the fzf flow in a terminal window (macOS) or a helpful error.
func Run() error {
	p := findPicker()
	if p == nil {
		if runtime.GOOS == "darwin" {
			// zero-dependency fallback: fzf UI in a new Terminal window
			return openTerminal()
		}
		return fmt.Errorf("GUI ピッカーが見つかりません。walker をインストールするか、KB_PICKER でコマンドを指定するか、ターミナルで `kb` を使ってください")
	}

	lines, err := renderLines()
	if err != nil {
		return err
	}
	entries := []string{aiEntry}
	if hasHistory() {
		entries = append(entries, historyEntry)
	}
	entries = append(entries, lines...)

	sel, err := runPicker(p, "Keybinds", entries)
	if err != nil {
		return err
	}
	switch strings.TrimSpace(sel) {
	case aiEntry:
		return askFlow(p)
	case historyEntry:
		return historyFlow(p)
	}
	return nil
}

// askFlow prompts for a question, then shows the answer in a terminal
// window (which runs `kb ask` itself).
func askFlow(p *picker) error {
	question, err := inputText(p, "キーバインドについて質問…")
	if err != nil {
		return err
	}
	question = strings.TrimSpace(question)
	if question == "" {
		return nil
	}
	return openTerminal("ask", question)
}

// historyFlow lists past questions; selecting one re-displays the stored
// answer instantly (no API call).
func historyFlow(p *picker) error {
	entries, err := history.List()
	if err != nil || len(entries) == 0 {
		return err
	}
	lines := make([]string, 0, len(entries))
	for i, e := range entries {
		lines = append(lines, fmt.Sprintf("%3d) %s  — %s",
			i+1, e.Question, e.Time.Format("01/02 15:04")))
	}
	sel, err := runPicker(p, "AI 質問の履歴", lines)
	if err != nil {
		return err
	}
	idx, _, ok := strings.Cut(strings.TrimSpace(sel), ")")
	if !ok {
		return nil
	}
	idx = strings.TrimSpace(idx)
	if _, err := strconv.Atoi(idx); err != nil {
		return nil
	}
	return openTerminal("history", "show", idx)
}

// inputText asks the user to type free text. walker has an input-only
// mode; macOS uses a native osascript dialog; custom pickers get an empty
// list (dmenu-likes return the typed query).
func inputText(p *picker, prompt string) (string, error) {
	switch {
	case p.kind == "walker":
		return runPickerArgv([]string{"walker", "--dmenu", "-I", "-p", prompt}, "")
	case runtime.GOOS == "darwin":
		out, err := exec.Command("osascript", "-e",
			fmt.Sprintf(`text returned of (display dialog %q default answer "" with title "kb")`, prompt)).Output()
		if err != nil {
			return "", nil // dialog cancelled
		}
		return string(out), nil
	default:
		return runPickerArgv(p.argv(prompt), "")
	}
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

func runPicker(p *picker, prompt string, lines []string) (string, error) {
	return runPickerArgv(p.argv(prompt), strings.Join(lines, "\n"))
}

func runPickerArgv(argv []string, input string) (string, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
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
// readable from the GUI flow. No args → the fzf UI.
func openTerminal(kbArgs ...string) error {
	self, err := os.Executable()
	if err != nil {
		self = "kb"
	}
	quoted := make([]string, 0, len(kbArgs)+1)
	quoted = append(quoted, strconv.Quote(self))
	for _, a := range kbArgs {
		quoted = append(quoted, strconv.Quote(a))
	}
	script := strings.Join(quoted, " ")
	if len(kbArgs) > 0 {
		script += "; printf '\\n\\033[2m[何かキーを押すと閉じます]\\033[0m'; read -n1 -s"
	}

	if runtime.GOOS == "darwin" {
		return openTerminalDarwin(script)
	}
	return exec.Command("xdg-terminal-exec", "--", "bash", "-lc", script).Start()
}

// openTerminalDarwin runs the script in a new window of Terminal.app (or
// KB_TERMINAL_APP) via a self-deleting .command file — this avoids
// osascript quoting entirely.
func openTerminalDarwin(script string) error {
	f, err := os.CreateTemp("", "kb-*.command")
	if err != nil {
		return err
	}
	content := "#!/bin/bash\nclear\n" + script + "\nrm -- \"$0\"\n"
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	f.Close()
	if err := os.Chmod(f.Name(), 0o755); err != nil {
		return err
	}
	app := os.Getenv("KB_TERMINAL_APP")
	if app == "" {
		app = "Terminal"
	}
	return exec.Command("open", "-a", app, f.Name()).Run()
}

// ignoreCancel maps picker cancellation exit codes (1/130) to nil.
func ignoreCancel(err error) error {
	if ee, ok := err.(*exec.ExitError); ok && (ee.ExitCode() == 1 || ee.ExitCode() == 130) {
		return nil
	}
	return err
}
