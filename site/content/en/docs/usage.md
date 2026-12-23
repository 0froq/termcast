---
title: Usage
description: Install termcast, learn the keys, prefix views and the local browser terminal.
order: 1
---

## Install

Build termcast from source with Go 1.26 or newer, Xcode command line tools and cgo for the macOS bridges:

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

From a checkout:

```sh
make build
make check
```

## Start the launcher

```sh
termcast
termcast --cwd /path/to/project
termcast --config /path/to/config.toml
termcast --inline
```

`--cwd` passes the current directory to `oo` so repository-local rules can apply.

## Keys

| Key                                       | Action                         |
| ----------------------------------------- | ------------------------------ |
| `↑` / `↓`, `Ctrl+P` / `Ctrl+N` / `Ctrl+J` | Move selection                 |
| `Enter`                                   | Run the selected action        |
| `Ctrl+K`                                  | Open the action panel          |
| `Esc`                                     | Return to root; exit from root |
| `Ctrl+C`                                  | Exit                           |

## Shell integration (zsh)

Install the zsh integration after installing the binary:

```sh
termcast shell install
termcast shell status
termcast shell uninstall
```

`termcast shell install` writes `~/.config/termcast/shell.zsh` and adds a managed block to `~/.zshrc`. In a new shell, typing `termcast ` with a trailing space immediately opens `termcast --inline`. Inline mode shows the query as a plain command-line row without the boxed input, keeps a 16-row panel (or the terminal height when smaller), and scrolls the prompt up when it is near the bottom so the panel fits. The panel clears when termcast exits. `termcast --inline` can also be run directly without switching to the alternate screen. To run a termcast CLI subcommand while the widget is active, prefix it with `command`, for example `command termcast shell uninstall`. Only zsh is supported for the space-key trigger.

## Prefix views

Type a prefix followed by a space to switch sources:

| Prefix    | View              |
| --------- | ----------------- |
| `clip `   | Clipboard history |
| `file `   | File search       |
| `emoji `  | Emoji             |
| `app `    | Applications      |
| `sys `    | System commands   |
| `snip `   | Snippets          |
| `script ` | Script commands   |
| `lo `     | Local dev servers |

Prefixes are configurable under `[prefixes]` and matched case-insensitively. A trailing space is required so words like `clippy` do not trigger a view. Each prefix view also appears as a `VIEW` result in the root list; Enter opens that view. Enabled plugins can declare their own prefix view, for example `demo ` from the demo manifest.

## Plugins (SDK v1)

Plugin manifests are top-level TOML files in `[plugins] dirs` (default `~/.config/termcast/plugins`). A manifest declares `name`, `command`, optional `args`, and a `mode` of `root`, `prefix` or `both` with an optional `prefix`. Each enabled plugin runs as one persistent JSON Lines stdio process.

```toml
name = "Demo"
command = "python3"
args = ["~/.config/termcast/plugins/demo.py"]
mode = "both"
prefix = "demo"
timeout_ms = 3000
```

termcast sends `query`, `preview` and `invoke` requests. Items include a title, subtitle, searchable text, text preview, local image path (`png`, `jpg`, `jpeg` or `gif`) and actions. Actions can declare ordered parameters: termcast prompts for them in order and sends the values keyed by name. Plugin candidates use the normal ranking, action panel and inline image preview. Requests time out, stale queries are canceled, and plugin errors stay in the status bar instead of affecting the rest of the TUI. The full protocol reference is in `docs/plugin-sdk.md`; a runnable example lives in `examples/plugins/`.

## Ranking

Search uses fzf matching plus source weight, usage count capped at 20, and a 7-day recency bonus. Usage is stored in SQLite. The Open With picker shares app usage, and tracked actions re-rank the current list in place.

## Clipboard and daemon

`termcast daemon` watches the macOS pasteboard for text and images and maintains the app index and exchange rates. Install the LaunchAgent with:

```sh
termcast daemon install
```

The socket lives at `$TMPDIR/termcast.sock`.

## Doctor and favorites

Run `termcast doctor` to check config, SQLite store, daemon, LaunchAgent, required
macOS commands and the terminal environment. A healthy setup exits 0.

Use the action panel (`Ctrl+K`) to pin a result with **Pin to top**. Pinned items
show `★` and rank first; type in the action panel to filter its actions.

## Browser terminal

```sh
termcast web
termcast web --no-open
```

`termcast web` listens on `127.0.0.1` with a random port and token, opens the page in your browser, and runs termcast inside your login shell configuration (`$SHELL -l -i -c`). The page, xterm.js, fit addon and image addon are embedded in the binary. Press `Ctrl+C` in the host terminal to stop it early. App icons and clipboard images render through the iTerm2 inline image protocol, and xterm.js uses a 1.0 line height so box-drawing borders connect.

## Configuration

The config file is `~/.config/termcast/config.toml`. Snippets live in `~/.config/termcast/snippets/*.toml`. Script commands are scanned from `[scripts] dirs` and read metadata from leading `# @termcast.*` comment headers. Plugin manifests live in `[plugins] dirs` (default `~/.config/termcast/plugins`) and follow the Plugin SDK v1 protocol in `docs/plugin-sdk.md`.
