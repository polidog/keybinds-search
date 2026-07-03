// Package ai answers natural-language questions about the keybindings.
//
// Backend selection (first match wins):
//  1. KB_AI_BACKEND env var: "gemini" | "claude" | "claude-cli"
//  2. GEMINI_API_KEY (or GOOGLE_API_KEY) set → Gemini API
//  3. ANTHROPIC_API_KEY set → Anthropic API
//  4. local `claude` CLI (Claude Code subscription auth)
package ai

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"google.golang.org/genai"
)

const systemPrompt = `あなたはキーバインドのヘルプアシスタントです。
以下は herdr(ターミナルマルチプレクサ)と LazyVim(Neovim)の全キーバインド一覧です。
ユーザーの質問に対して、該当するキーバインドを日本語で簡潔に答えてください。

ルール:
- キーは一覧にある表記のまま正確に示す(herdr の prefix はデフォルト ctrl+b)
- どのツール(herdr / lazyvim)のバインドかを明示する
- 該当が複数あれば全部挙げる。なければ「該当なし」と正直に言う
- 一覧にないキーバインドを推測ででっち上げない`

const (
	defaultGeminiModel = "gemini-2.5-flash"
	claudeModel        = anthropic.ModelClaudeOpus4_8
)

// Ask answers a question using the first available backend.
// Returns the answer text and the backend name that produced it.
func Ask(ctx context.Context, question, bindingsList string) (answer, backend string, err error) {
	switch pickBackend() {
	case "gemini":
		answer, err = askGemini(ctx, question, bindingsList)
		return answer, "gemini", err
	case "claude":
		answer, err = askClaudeAPI(ctx, question, bindingsList)
		return answer, "claude", err
	case "claude-cli":
		answer, err = askClaudeCLI(question, bindingsList)
		return answer, "claude-cli", err
	}
	return "", "", fmt.Errorf(
		"利用できる AI バックエンドがありません。GEMINI_API_KEY か ANTHROPIC_API_KEY を設定するか、claude CLI をインストールしてください")
}

func pickBackend() string {
	if b := os.Getenv("KB_AI_BACKEND"); b != "" {
		return b
	}
	if os.Getenv("GEMINI_API_KEY") != "" || os.Getenv("GOOGLE_API_KEY") != "" {
		return "gemini"
	}
	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		return "claude"
	}
	if _, err := exec.LookPath("claude"); err == nil {
		return "claude-cli"
	}
	return ""
}

func geminiModel() string {
	if m := os.Getenv("KB_GEMINI_MODEL"); m != "" {
		return m
	}
	return defaultGeminiModel
}

func askGemini(ctx context.Context, question, bindingsList string) (string, error) {
	// APIKey omitted: the SDK reads GEMINI_API_KEY / GOOGLE_API_KEY itself.
	client, err := genai.NewClient(ctx, &genai.ClientConfig{Backend: genai.BackendGeminiAPI})
	if err != nil {
		return "", fmt.Errorf("gemini client: %w", err)
	}
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: systemPrompt + "\n\n<keybindings>\n" + bindingsList + "\n</keybindings>"}},
		},
	}
	result, err := client.Models.GenerateContent(ctx, geminiModel(), genai.Text(question), config)
	if err != nil {
		return "", fmt.Errorf("gemini api: %w", err)
	}
	return strings.TrimSpace(result.Text()), nil
}

func askClaudeAPI(ctx context.Context, question, bindingsList string) (string, error) {
	client := anthropic.NewClient()
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     claudeModel,
		MaxTokens: 1024,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt + "\n\n<keybindings>\n" + bindingsList + "\n</keybindings>"},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(question)),
		},
	})
	if err != nil {
		return "", fmt.Errorf("anthropic api: %w", err)
	}
	var out strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			out.WriteString(t.Text)
		}
	}
	return strings.TrimSpace(out.String()), nil
}

func askClaudeCLI(question, bindingsList string) (string, error) {
	prompt := systemPrompt + "\n\n<keybindings>\n" + bindingsList + "\n</keybindings>\n\n質問: " + question
	cmd := exec.Command("claude", "-p", prompt)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("claude cli: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
