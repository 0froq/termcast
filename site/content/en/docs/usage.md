---
title: Usage
description: Install termcast, learn the keys, shell integration and prefix views.
order: 1
---

## Install

Build termcast from source with Go 1.26 or newer, Xcode command line tools and cgo for the macOS bridges:

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

From a checkout, build and install locally:

```sh
make install
scripts/install.sh --help
```

`make install` runs `scripts/install.sh`, which builds from the checkout and
installs `termcast` to `~/.local/bin` by default. Use `--prefix DIR` or
`--bin-dir DIR` to choose another location. By default it also runs
`<install-dir>/termcast shell install`; pass `--no-shell` to skip shell
integration. Re-run the script to update, or run `termcast update` to rebuild
and install the latest release with `go install` (Go 1.26+ and Xcode command
line tools are required).
`scripts/install.sh --uninstall` (or `make uninstall`) removes the binary and
managed shell integration while leaving config and data files unchanged.

Other checkout targets:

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

`--cwd` sets the directory used by the built-in oo resolver and the shell, and gives context ranking the working directory and repository name.

## oo arguments

[oo](https://github.com/trimwork/oo) is a small terminal opener that turns shorthands such as `:3000`, `owner/repo#225` and `src/app.ts:42` into a URL, file or command. termcast embeds the oo resolver, so you can type an oo argument directly in the root search, see the resolved target, and press `Enter` to open it.

Presets cover `:3000`, `example.com`, `#225`, `owner/repo#225`, `owner/repo`, `pr`, `branch`, `commit`, `repo`, `src/app.ts:42`, and existing files and directories. A colon followed by a non-numeric name, such as `:my-repo`, `:owner/my-repo`, `:my-worktree`, `:my-repo@my-worktree`, or `:my-repo@main`, resolves a localhost dev server through `lo --json`. The part after `@` matches either a worktree name or a branch name. The resolver reads the same `~/.config/oo/config.toml` rules (`OO_CONFIG` and `XDG_CONFIG_HOME` also apply), and the `oo` command does not need to be installed. Set `oo = ""` under `[integrations]` to disable the resolver. Command rules ask for confirmation in the launcher. If you only want the opener in a terminal, use oo on its own.

## Keys

| Key                                       | Action                                                       |
| ----------------------------------------- | ------------------------------------------------------------ |
| `↑` / `↓`, `Ctrl+P` / `Ctrl+N` / `Ctrl+J` | Move selection                                               |
| `Enter`                                   | Run the selected action                                      |
| `Ctrl+K`                                  | Open the action panel                                        |
| `Esc`                                     | Return to the root view                                      |
| `Ctrl+Q` (configurable via `[keys] quit`) | Exit                                                         |
| `Ctrl+C`                                  | Exit from the launcher; forwarded to the shell in shell mode |

In list views, click selects a row, double-click runs it, and the mouse wheel moves the selection.

## Shell integration (zsh, bash, fish)

Install the zsh integration after installing the binary:

```sh
termcast shell install
termcast shell status
termcast shell uninstall
```

`termcast shell install` detects `$SHELL` and writes a managed snippet plus a `# >>> termcast shell integration >>>` block in the matching startup file: `~/.config/termcast/shell.zsh` sourced from `~/.zshrc`, `~/.config/termcast/shell.bash` sourced from `~/.bashrc` (Bash 4+ is required for the readline space hook; macOS's bundled Bash 3.2 lacks `READLINE_LINE` support), or `~/.config/termcast/shell.fish` sourced from `~/.config/fish/config.fish`. In a new shell, typing `termcast ` with a trailing space immediately opens `termcast --inline`. Inline mode shows the query as a plain command-line row without the boxed input, keeps a 16-row panel (or the terminal height when smaller), and scrolls the prompt up when it is near the bottom so the panel fits. The panel clears when termcast exits. `termcast --inline` can also be run directly without switching to the alternate screen. To run a termcast CLI subcommand while the widget is active, prefix it with `command`, for example `command termcast shell uninstall`. `termcast shell install` works for zsh, bash and fish. Only the zsh space trigger has been live-tested; the bash and fish snippets are provided but not live-tested (Bash 4+ required).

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
| `> `      | Persistent shell  |
| `pin `    | Pin entries       |

Prefixes are configurable under `[prefixes]` and matched case-insensitively. A trailing space is required so words like `clippy` do not trigger a view. The shell prefix defaults to `>`; set `shell = " "` under `[prefixes]` to trigger the shell with a single leading Space instead. Type `> ` at the launcher to open an embedded persistent shell session below the disabled input box inside a labelled termcast frame: it runs your normal `$SHELL` as a login interactive shell in a PTY, so startup files, aliases, functions, prompts, cwd, exported variables, history and interactive programs behave like your outer terminal. At an idle shell prompt `Esc` returns to termcast; when a foreground job is running, `Esc` is sent to that job instead, so you only leave the shell after it finishes. `Ctrl+]` always returns to termcast without closing the shell; type `> ` again to resume the same session. `PgUp`/`PgDn` or the mouse wheel scroll shell history; mouse clicks, drags and wheel events are forwarded to foreground programs that enable mouse reporting, and alternate-screen programs without mouse reporting receive wheel events as Up/Down keys. Shell programs can also display Kitty and Sixel inline images when the outer terminal supports image rendering. `exit` closes the shell and returns to the launcher. Leaving the terminal resets an idle shell to the launcher while a running foreground program keeps the shell view. Type `pin ` to show the full launcher list and press `Enter` to pin or unpin the selected entry. Each prefix view also appears as a `VIEW` result in the root list; Enter opens that view. Enabled plugins can declare their own prefix view, for example `demo ` from the demo manifest.

## Action mode

Type `.` after an exact item match in any list to open its actions. Spaces are ignored when matching the item name, and the matched item is shown as a prefix badge with its proper casing and a trailing `.`. The list shows lowercase action IDs with spaces and punctuation removed. Keep typing to filter the actions and press `Enter` to run the selected one. For example, `grokbot.` opens Grok Bot's actions and `grokbot.quit` quits it. Backspace on an empty action query returns to the normal list, and `Esc` returns to the launcher.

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

Search uses fzf matching plus source weight, usage count capped at 20, and a 7-day recency bonus. Usage is stored in SQLite. The Open With picker shares app aliases, context, and usage, and tracked actions re-rank the current list in place.

Add search aliases under `[aliases]`. Use `bundle:<CFBundleIdentifier>` for an app, or an exact candidate key such as `app:<path>`, `script:<path>`, `snippet:<path>`, `file:<path>`, `sys:<id>`, `clip:<id>`, or `lo:<pid>:<port>`:

```toml
[aliases]
"bundle:com.mitchellh.ghostty" = ["terminal", "term"]
"script:/Users/me/.config/termcast/scripts/deploy" = ["ship"]
```

Aliases match with fuzzy search, work for short queries, and never change the displayed title. An alias match adds `alias_boost` (default 10), and the preview lists active aliases. `[emoji.aliases]` and `[prefixes]` keep their existing behavior.

Context ranking uses names from the effective working directory and its enclosing git repository (including the main repository name for a worktree). Apps, scripts, snippets, files, `lo` servers, and `oo` results matching a context name at a word boundary in their key, title, search text, alias, or bundle id get an additive `context_boost` (default 10), whether the query is empty or not. The preview shows `Context boost: +10 (matches "name")`. Set `context = false` or `context_boost = 0` under `[ranking]` to disable it. The boost is additive, so fzf match quality, source weight, usage, and recency still apply, and pinned favorites remain first.

## Clipboard and daemon

`termcast daemon` watches the macOS pasteboard for text and images and maintains the app index and exchange rates. Install the LaunchAgent with:

```sh
termcast daemon install
```

The socket lives at `$TMPDIR/termcast.sock`.

## Doctor and favorites

Run `termcast doctor` to check config, SQLite store, daemon, LaunchAgent, required
macOS commands and the terminal environment. A healthy setup exits 0.

Use the action panel (`Ctrl+K`) to pin a result with **Pin to top**, or type
`pin ` to open the full launcher list and press `Enter` to pin or unpin the selected
entry. Pinned items show `★`, appear at the top with no query, and rank first;
type in the action panel to filter its actions.

## Configuration

The config file is `~/.config/termcast/config.toml`. Snippets live in `~/.config/termcast/snippets/*.toml`. Script commands are scanned from `[scripts] dirs` and read metadata from leading `# @termcast.*` comment headers. Plugin manifests live in `[plugins] dirs` (default `~/.config/termcast/plugins`) and follow the Plugin SDK v1 protocol in `docs/plugin-sdk.md`.

Search aliases use `[aliases]` with `bundle:<bundle id>` or exact candidate keys, and `[ranking]` controls `context`, `context_boost`, and `alias_boost` (defaults: `true`, `10`, `10`).

## Script command examples

Executable scripts in `[scripts] dirs` (default `~/.config/termcast/scripts`) use leading `# @termcast.*` comments for metadata and support `silent`, `inline` and `fullOutput` modes. Ready-to-use examples live in `examples/scripts/`: `git-branch.sh` copies the current branch or detached commit, and `timestamp.sh` prompts for an optional `strftime` format. Copy them to your scripts directory or add the checkout's `examples/scripts` path to `[scripts] dirs`; keep them executable.
