# keybinds-search (`kb`)

herdr と LazyVim のキーバインドを1つの検索空間に統合して fuzzy 検索・AI 質問できるツール。

「`prefix+?` のヘルプは検索できない」「which-key は Neovim に入らないと見えない」
「そもそもどのツールのキーだったか思い出せない」を解決する。

## インストール

```sh
go install github.com/polidog/keybinds-search/cmd/kb@latest
```

またはソースから:

```sh
git clone https://github.com/polidog/keybinds-search
cd keybinds-search
go build -o kb ./cmd/kb
install -m 755 kb ~/.local/bin/
```

### 必要なもの

- 必須: なし(herdr / Neovim は入っている分だけ抽出される)
- ターミナル検索: `fzf`
- GUI ポップアップ(`kb menu`):
  - Linux: `walker` + `xdg-terminal-exec`(Omarchy なら標準搭載)
  - macOS: `choose`(`brew install choose-gui`)があればポップアップ、
    無ければ Terminal.app で fzf が開く。質問入力はネイティブダイアログ
  - どの環境でも `KB_PICKER` 環境変数で dmenu 互換コマンドに差し替え可
    (例: `KB_PICKER="rofi -dmenu"`)。ターミナルアプリは `KB_TERMINAL_APP`
- AI 質問: 下記バックエンドのいずれか

## 使い方

```
kb                 # ターミナルで fzf による fuzzy 検索
kb ask <質問>       # AI に自然言語で質問(例: kb ask "ペインを左に移動したい")
kb history [N]     # 過去の AI 質問一覧 / N番目の回答を再表示
kb list            # 全バインドを整形テキストで出力
kb menu            # walker ポップアップ(Hyprland キーバインド用)
kb json            # 統一スキーマの JSON を出力
kb refresh         # キャッシュを無視して再抽出
```

### Hyprland (Omarchy) 連携

`~/.config/hypr/bindings.conf` に:

```
bindd = SUPER SHIFT, K, Keybinds search, exec, kb menu
```

walker の一覧には「🤖 AI に質問する…」「🕘 AI 質問の履歴」の項目があり、
質問すると回答がターミナルウィンドウで開く。履歴は API を呼ばず即表示される。

### Raycast 連携(macOS)

Raycast の Script Command として登録すると、Raycast からキーバインド検索と
AI 質問ができる。以下を `~/raycast-scripts/` などに保存して実行権限を付け、
Raycast の Extensions → Script Commands でそのディレクトリを追加する。

**キーバインド検索**(`kb-search.sh`):

```bash
#!/bin/bash
# @raycast.schemaVersion 1
# @raycast.title Search Keybinds
# @raycast.mode fullOutput
# @raycast.icon ⌨️
# @raycast.packageName kb
# @raycast.argument1 { "type": "text", "placeholder": "キーワード(省略で全件)", "optional": true }
export PATH="$HOME/.local/bin:$HOME/go/bin:$PATH"
if [ -n "${1:-}" ]; then
  kb list | grep -i -- "$1" || echo "該当なし: $1"
else
  kb list
fi
```

**AI に質問**(`kb-ask.sh`):

```bash
#!/bin/bash
# @raycast.schemaVersion 1
# @raycast.title Ask Keybinds AI
# @raycast.mode fullOutput
# @raycast.icon 🤖
# @raycast.packageName kb
# @raycast.argument1 { "type": "text", "placeholder": "例: ペインを左に移動したい" }
export PATH="$HOME/.local/bin:$HOME/go/bin:$PATH"
kb ask "$1"
```

補足:

- Raycast は PATH をほぼ引き継がないので、スクリプト内で `kb` の場所を PATH に足すこと
- AI バックエンドの API キーは Raycast 環境に渡らないため、`launchctl setenv GEMINI_API_KEY ...`
  で設定するか、スクリプト内で `export GEMINI_API_KEY=...` する
- 過去の質問は `kb history` を同じ要領で Script Command 化すれば見られる

## AI バックエンド

最初にマッチしたものが使われる:

| 優先 | 条件 | バックエンド |
|---|---|---|
| 0 | `KB_AI_BACKEND=gemini\|claude\|claude-cli` | 明示指定 |
| 1 | `GEMINI_API_KEY`(or `GOOGLE_API_KEY`) | Gemini API(既定 `gemini-2.5-flash`、`KB_GEMINI_MODEL` で変更) |
| 2 | `ANTHROPIC_API_KEY` | Anthropic API(`claude-opus-4-8`) |
| 3 | `claude` CLI がある | Claude Code のサブスク認証(`claude -p`) |

全キーバインド一覧をコンテキストとして渡すので「〜したいけどキーは?」の逆引きが
自然言語でできる。一覧にないバインドは答えない設計。

## ソースの拡張

デフォルトでは **herdr** と **LazyVim** のキーバインドを抽出する(未導入のツールは
自動でスキップ)。以下の2つの方法で任意のツールを追加できる。追加分も含めて
すべて `~/.cache/kb/binds.json` に統合キャッシュされ、監視対象ファイルの変更で
自動再抽出される。`kb sources` で有効なソース一覧と件数を確認できる。

### 1. 静的 JSON(コード不要)

`~/.config/kb/bindings.d/*.json` に統一スキーマの配列を置くだけ:

```json
[
  {"keys": ["ctrl+shift+t"], "action": "new_tab", "desc": "新しいタブを開く"}
]
```

`source` を省略するとファイル名が使われる。手で覚えたいショートカットの
メモ置き場としても使える。

### 2. プラグイン(実行可能ファイル)

`~/.config/kb/plugins/` に実行可能ファイルを置く。言語は問わない。契約は2つ:

| 呼び出し | 必須 | 出力 |
|---|---|---|
| `<plugin> extract` | ✅ | 統一スキーマの JSON 配列を stdout に |
| `<plugin> watch` | 任意 | キャッシュ無効化の監視対象パス(改行区切り)。未実装ならプラグインファイル自身のみ監視 |

スキーマ: `{"source", "context", "keys": [...], "action", "desc", "origin"}`
(`source`/`origin` は省略時に補完される)

例として Hyprland プラグイン(`hyprctl binds -j` ベース)を同梱している:

```sh
cp examples/plugins/hyprland ~/.config/kb/plugins/
kb refresh && kb sources
```

## アーキテクチャ

```
cmd/kb/                    CLI エントリポイント
internal/binding/          統一スキーマ(source/context/keys/action/desc/origin)と整形
internal/source/           Source インターフェースとソース発見(registry)
internal/source/herdr/     組み込み: デフォルト表 + ~/.config/herdr/config.toml をマージ
internal/source/lazyvim/   組み込み: nvim --headless で vim.api.nvim_get_keymap をダンプ
internal/source/jsonfile/  ~/.config/kb/bindings.d/*.json
internal/source/plugin/    ~/.config/kb/plugins/*(extract/watch プロトコル)
internal/cache/            ~/.cache/kb/binds.json(全ソースの監視パスの mtime ハッシュで無効化)
internal/ai/               Gemini / Anthropic / claude CLI バックエンド
internal/history/          ~/.local/state/kb/history.jsonl(AI 質問の履歴)
internal/menu/             walker / fzf フロント
examples/plugins/          プラグインの例(hyprland)
```

- キャッシュヒット時は数ms。設定変更時のみ再抽出(nvim 起動を含む)
- herdr はランタイム API がないため、ドキュメント記載のデフォルト表を同梱している。
  herdr のアップデートでデフォルトが変わったら `internal/source/herdr/herdr.go` を更新
- LazyVim 側は起動時登録の keymap + lazy.nvim のプレースホルダを拾うので、
  遅延ロードプラグインのバインドも含まれる

## License

MIT
