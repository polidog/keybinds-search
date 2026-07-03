// kb — unified keybinding search for herdr + LazyVim.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/polidog/keybinds-search/internal/ai"
	"github.com/polidog/keybinds-search/internal/binding"
	"github.com/polidog/keybinds-search/internal/cache"
	"github.com/polidog/keybinds-search/internal/history"
	"github.com/polidog/keybinds-search/internal/menu"
)

// set via -ldflags by GoReleaser
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const usage = `kb — unified keybinding search for herdr + LazyVim

Usage:
  kb                 interactive fuzzy search in the terminal (fzf)
  kb ask <質問>       AI に自然言語で質問 (例: kb ask "ペインを左に移動したい")
  kb history [N]     過去の AI 質問一覧 / N番目の回答を表示 (history show N)
  kb list            print all bindings as aligned text
  kb sources         list active sources (builtin / bindings.d / plugins)
  kb menu            show bindings in walker (for a Hyprland keybind)
  kb json            dump unified bindings as JSON
  kb refresh         force re-extraction (ignores cache)

AI backends (first match wins):
  KB_AI_BACKEND=gemini|claude|claude-cli で明示指定
  GEMINI_API_KEY / GOOGLE_API_KEY   → Gemini API (KB_GEMINI_MODEL で変更可)
  ANTHROPIC_API_KEY                 → Anthropic API
  claude CLI                        → Claude Code のサブスク認証
`

func main() {
	cmd := "fzf"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "refresh":
		if _, err := cache.Get(true); err != nil {
			fatal(err)
		}
		fmt.Println("kb: cache refreshed")
	case "json":
		bindings, err := cache.Get(false)
		if err != nil {
			fatal(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(bindings)
	case "list":
		lines, err := renderLines()
		if err != nil {
			fatal(err)
		}
		fmt.Println(strings.Join(lines, "\n"))
	case "ask":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, `usage: kb ask "質問"`)
			os.Exit(2)
		}
		if err := runAsk(strings.Join(os.Args[2:], " ")); err != nil {
			fatal(err)
		}
	case "sources":
		for _, line := range cache.Sources() {
			fmt.Println(line)
		}
	case "history":
		if err := runHistory(os.Args[2:]); err != nil {
			fatal(err)
		}
	case "menu":
		if err := menu.RunWalker(); err != nil {
			fatal(err)
		}
	case "fzf":
		if err := menu.RunFzf(); err != nil {
			fatal(err)
		}
	case "version", "-v", "--version":
		fmt.Printf("kb %s (commit %s, built %s)\n", version, commit, date)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "kb: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "kb: %v\n", err)
	os.Exit(1)
}

func renderLines() ([]string, error) {
	bindings, err := cache.Get(false)
	if err != nil {
		return nil, err
	}
	return binding.RenderLines(bindings), nil
}

func runAsk(question string) error {
	lines, err := renderLines()
	if err != nil {
		return err
	}
	answer, backend, err := ai.Ask(context.Background(), question, strings.Join(lines, "\n"))
	if err != nil {
		return err
	}
	fmt.Println(answer)
	if err := history.Append(history.Entry{
		Time: time.Now(), Question: question, Answer: answer, Backend: backend,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "kb: history write: %v\n", err)
	}
	return nil
}

func runHistory(args []string) error {
	entries, err := history.List()
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Println("履歴はまだありません")
		return nil
	}

	// `kb history show N` (or `kb history N`) → print one stored answer
	showIdx := 0
	if len(args) >= 2 && args[0] == "show" {
		showIdx, _ = strconv.Atoi(args[1])
	} else if len(args) == 1 {
		showIdx, _ = strconv.Atoi(args[0])
	}
	if showIdx > 0 {
		if showIdx > len(entries) {
			return fmt.Errorf("履歴 %d は存在しません(全%d件)", showIdx, len(entries))
		}
		e := entries[showIdx-1]
		fmt.Printf("\033[1m質問:\033[0m %s\n\033[2m(%s, %s)\033[0m\n\n%s\n",
			e.Question, e.Time.Format("2006-01-02 15:04"), e.Backend, e.Answer)
		return nil
	}

	for i, e := range entries {
		fmt.Printf("%3d) %s  — %s [%s]\n",
			i+1, e.Question, e.Time.Format("01/02 15:04"), e.Backend)
	}
	return nil
}
