# termcast

An open-source launcher that lives in your terminal. It reuses your terminal
emulator's Quick Terminal instead of drawing its own floating window, starts in
milliseconds, and exits after running an action.

termcast is written in Go with Bubble Tea, Lip Gloss and Bubbles. Search ranking
uses fzf's matching algorithm, local state lives in SQLite, and everything is
designed to run offline.

## Features

- **Apps** — search applications from `/Applications`, `~/Applications` and
  `/System/Applications` by English name, filename, bundle id or localized
  Chinese name. The preview shows the app icon. Open, Quit, Force Quit, or
  reveal in Finder.
- **Usage-aware ranking** — fzf match score plus source weight, usage count
  (capped at 20) and a 7-day recency bonus, with optional search aliases and a
  small context boost for the current directory or repository. The Open With
  app picker shares app aliases, context, and usage, and a tracked action
  re-ranks the current list in place while keeping the selection on the same
  item.
- **Favorites and action search** — pin any result to the top from the action
  panel. Pinned items outrank other matches, and the action panel has its own
  live filter.
- **Calculator & converters** — live math expressions, currency conversion
  (`100usd`, `300jpy`, `3usd to jpy`), unit conversion (`3cm`, `1 m to ft`,
  `100 c to f`) and time/date helpers (`3pm pst`, `3pm pst to cst`,
  `days until 2026-12-31`, `today + 3 weeks`). Enter copies the result.
- **System commands** — lock, sleep, toggle dark mode, empty trash, mute and
  volume, Wi-Fi, Bluetooth, desktop icons, restart Finder, shut down, restart.
  Destructive commands ask for confirmation first.
- **Clipboard history** — the background daemon watches the macOS pasteboard
  for text and images, skips password-manager marker types, stores history in
  SQLite, and prunes by age, count and image cache size. The preview renders
  clipboard images inline. Pin, delete, search, filter by type, copy, paste and
  Quick Look are available.
- **File search** — Spotlight (`mdfind`) or directory scanning, debounced and
  cancellable while typing. Open, reveal in Finder, copy path, or open with a
  chosen app.
- **Emoji** — offline emoji table built from emojibase-data plus CLDR Chinese
  annotations, with configurable aliases.
- **Snippets** — `~/.config/termcast/snippets/*.toml` with `{date}`, `{time}`,
  `{datetime}`, `{clipboard}`, `{cursor}` and interactive `{argument name="…"}`
  / `{input}` placeholders.
- **Script Commands** — any executable script with `# @termcast.*` header
  metadata, supporting `silent`, `inline` and `fullOutput` modes and declared
  arguments.
- **Shell mode** — type `> ` (greater-than and a space) to open a persistent
  shell session embedded in the TUI, framed and labelled as termcast. It runs
  your normal `$SHELL` as a login and interactive shell in a PTY, so startup
  files, aliases, functions, prompt, cwd, exported variables, history and
  interactive programs all behave like the outer terminal. `Esc` at the idle
  shell prompt (or `Ctrl+]` anywhere) returns to the launcher without stopping
  the shell; when a foreground program is running, `Esc` is sent to that
  program instead. Type `> ` again to resume the same session. `PgUp`/`PgDn`
  scroll history; `exit` closes the shell and returns to the launcher.
- **Plugins (SDK v1)** — manifests in `~/.config/termcast/plugins/*.toml`
  launch persistent JSON Lines stdio plugins that contribute root search
  results or a prefix view. Items carry searchable text, text previews, local
  image previews and actions with ordered parameter prompts. Timeouts, stale
  query cancellation and plugin errors stay isolated from the TUI. See
  [`docs/plugin-sdk.md`](docs/plugin-sdk.md) and the runnable
  [`examples/plugins/demo.py`](examples/plugins/demo.py).
- **oo integration** — debounced `oo --print <input>` preview and `oo <input>`
  open in the `--cwd` context; hidden when oo is not installed.
- **lo integration** — browse `lo --json` local dev servers, open them, kill or
  force-kill them with `lo kill`, copy the URL, and refresh after a kill. The
  lo command can point at a mock script while lo is under development.

## Install

macOS is the target platform. Building needs Go 1.26 or newer (the Go
toolchain switches automatically when supported), Xcode command line tools
(clang) and cgo for the thin Objective-C pasteboard/workspace layer.

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

From a checkout, build and install locally:

```sh
make install         # builds and installs to ~/.local/bin/termcast
make install PREFIX="$HOME/.local" INSTALL_FLAGS="--no-shell"
scripts/install.sh --help
```

`scripts/install.sh` (also invoked by `make install`) builds from the checkout
and atomically replaces `<prefix>/bin/termcast` (default prefix `~/.local`).
By default it then runs `<prefix>/bin/termcast shell install`. Pass
`--no-shell` to skip zsh integration, or `--prefix DIR` / `--bin-dir DIR` to
choose another location. Re-run it to update. `scripts/install.sh --uninstall`
(or `make uninstall`) removes the binary and managed zsh integration and leaves
config and data files alone. The installer only edits the managed shell block
and snippet, never other dotfile content, and does not add the install
directory to your PATH.

```sh
make build          # builds ./termcast
make dist           # builds dist/termcast_<version>_darwin_<arch>.tar.gz and SHA256SUMS
make check          # gofmt check, go vet, go test, build
```

Homebrew, code signing, notarization and auto-updates are not included yet.

## Website

The product site, docs, changelog and recipes live in [`site/`](site/README.md).

```sh
cd site
pnpm install
pnpm dev
pnpm generate
pnpm deploy
```

## Interface design

- A single-column, full-height canvas without a top header row: the input
  row (a square-cornered box in full screen, a plain command-line row inline)
  uses the terminal bar cursor, and a pinned status bar carries the result
  position and key hints.
- Prefix views show the active prefix (for example `clip`) as a reversed
  badge inside the input box or input row.
- On wide terminals (96+ columns) the list and preview sit side by side with a
  subtle gutter; narrower terminals stack them with a divider.
- Rows carry compact source tags (`APP`, `CALC`, `FX`, `CLIP`, `LO`, …) and
  right-aligned subtitles. The selected row is highlighted across its full
  width with a neutral gray background and a black or white side marker; tags
  are plain text, not colored pills.
- Previews have a small header, a rule, and styled `Label: value` metadata.
  App candidates show their app icon and clipboard image items render the
  image through the terminal's image protocol. Overlays (actions, confirmations,
  argument prompts, app picker, script output) use rounded cards.
- One adaptive light/dark monochrome palette: a black or white accent, neutral
  ink and gray surfaces, semantic green/amber/red for status only, and no
  tinted status bar background.

## Usage

```text
termcast [--cwd <path>] [--config <file>] [--inline]
termcast daemon
termcast daemon install|uninstall|status
termcast shell install|uninstall|status
termcast doctor
termcast --version
termcast -h | --help
```

- `termcast` opens the TUI. `--cwd <path>` passes the current tab directory from
  a quick-terminal recipe so `oo` can use repository-local rules and context
  ranking can detect the directory and repository name (honored when
  `[general] cwd_from_terminal = true`). `--inline` draws a 16-row panel below
  the cursor instead of switching to the alternate screen.
- `termcast daemon` runs the background daemon in the foreground.
- `termcast daemon install` writes
  `~/Library/LaunchAgents/com.0froq.termcast.plist`, creates the log directory
  and bootstraps the LaunchAgent with `launchctl`.
- `termcast daemon uninstall` boots it out and removes the plist.
- `termcast daemon status` prints the plist path and whether it is installed
  and loaded.
- `termcast shell install` writes the zsh integration snippet and a managed
  block in `~/.zshrc` so typing `termcast ` opens the inline launcher.
- `termcast shell uninstall` removes the managed block and snippet.
- `termcast shell status` prints the rc path, snippet path and installation
  state.
- `termcast doctor` checks config, store, daemon, LaunchAgent, required macOS
  commands and the current terminal environment. It returns non-zero only on
  failures.

### Shell integration (zsh)

Install the zsh integration after installing the binary:

```sh
termcast shell install
```

The checkout installer (`scripts/install.sh` / `make install`) runs this step
by default; pass `--no-shell` to skip it.

Open a new shell or run `source ~/.zshrc`. Typing `termcast ` (with a trailing
space) at the zsh prompt then opens `termcast --inline` immediately. Inline mode
draws the query as a plain command-line row without the boxed input, keeps a
16-row panel (or the terminal height when smaller), and scrolls the prompt up
when it is near the bottom so the panel fits. The panel region is cleared when
termcast exits. Other input keeps normal space behavior. To run a termcast CLI
subcommand while the widget is active (for example `termcast shell uninstall`),
prefix it with `command` or `\`, as in `command termcast shell uninstall`.

The installer writes `~/.config/termcast/shell.zsh` and adds a managed
`# >>> termcast shell integration >>>` block to `~/.zshrc`. `termcast shell
uninstall` removes both. The integration binds the space key in zsh's `emacs`
and `viins` keymaps and currently supports zsh only.

### Keys

| Key | Action |
| --- | --- |
| `↑` / `↓`, `Ctrl+P` / `Ctrl+N` / `Ctrl+J` | Move selection |
| `Enter` | Run the primary action |
| `Ctrl+K` (configurable via `[keys] action_panel`) | Open the Action Panel |
| `Esc` | Return to the root view from modes and overlays |
| `Ctrl+Q` (configurable via `[keys] quit`) | Exit |
| `Ctrl+C` | Exit from the launcher; forwarded to the shell in shell mode |
| `Backspace` (empty input) | Return from a subview to the root view |

The Action Panel lists every secondary action for the selected item. Start
typing to filter actions, use `↑` / `↓` to move, `Enter` to run. `Esc` clears the
filter first, then closes the panel. For destructive system commands and
clearing clipboard history, pressing `Enter` on the action asks for a second
confirmation; `Esc` cancels.

Every action panel includes **Pin to top** / **Unpin from top**. Favorites are
stored in SQLite, show a `★` in the list, and rank above other matching results.

### Search aliases and context ranking

Configure extra search aliases under `[aliases]`. Keys are either a stable
`bundle:<CFBundleIdentifier>` for apps or an exact candidate key such as
`app:<bundle path>`, `script:<path>`, `snippet:<path>`, `file:<path>`,
`sys:<id>`, `clip:<id>` or `lo:<pid>:<port>`:

```toml
[aliases]
"bundle:com.mitchellh.ghostty" = ["terminal", "term"]
"app:/Applications/Ghostty.app" = ["ssh"]
"script:/Users/me/.config/termcast/scripts/deploy" = ["ship"]
```

Aliases are extra fuzzy-searchable terms, work for short queries, and never
change the displayed title. An alias match adds `[ranking] alias_boost`
(default 10) to that result, and the preview lists the active aliases. Existing
`[emoji.aliases]` and `[prefixes]` keep working as before.

Context ranking derives names from the effective working directory and its
enclosing git repository (including the main repository name for a worktree).
Apps, scripts, snippets, files, `lo` servers and `oo` results whose key, title,
search text, alias, or bundle id contains one of those names at a word boundary
receive an additive `[ranking] context_boost` (default 10), for both empty and
non-empty queries. The preview shows `Context boost: +10 (matches "name")`.
Set `[ranking] context = false` or `context_boost = 0` to disable it. The boost
is additive on top of fzf matching, source weight, usage and recency, and
pinned favorites still rank first.

### Prefix views

Typing a prefix keyword followed by a space switches to that source's view:

| Prefix | View | Default |
| --- | --- | --- |
| `clip ` | Clipboard history | `clip` |
| `file ` | File search | `file` |
| `emoji ` | Emoji search | `emoji` |
| `lo ` | Local dev servers (`lo --json`) | `lo` |
| `app ` | Apps only | `app` |
| `sys ` | System commands only | `sys` |
| `snip ` | Snippets only | `snip` |
| `script ` | Script Commands only | `script` |
| `> ` | Persistent shell session | `>` |

Prefixes are configurable under `[prefixes]` and matched case-insensitively. A
trailing space is required so ordinary queries such as `clippy` are not
swallowed by a keyword. Type `> ` (greater-than followed by a space) to open
the embedded persistent shell session inside a labelled termcast frame: it
runs your normal `$SHELL` as a login interactive shell in a PTY, so startup
files, aliases, functions, prompts, cwd, exported variables, history and
interactive programs behave like your outer terminal. At an idle shell prompt
`Esc` returns to termcast; when a foreground job is running, `Esc` is sent to
that job instead, so you only leave the shell after it finishes. `Ctrl+]`
always returns to termcast without closing the shell; type `> ` again to
resume the same session. `PgUp`/`PgDn` scroll shell history, and `exit` closes
the shell and returns to the launcher. Each prefix view also appears as a `VIEW` result in the
root list; Enter opens that view. `Esc` or Backspace on an empty input returns
to the root view. Enabled plugins can also declare their own prefix view, for
example `demo ` from `examples/plugins/demo.toml`.

### Clipboard history

The daemon polls `NSPasteboard` every 400 ms and records text and PNG images in
`~/Library/Application Support/termcast/termcast.db`. Images are cached under
`~/Library/Application Support/termcast/clipboard/`. Items carrying any of
these pasteboard types are never stored:

- `org.nspasteboard.ConcealedType`
- `org.nspasteboard.TransientType`
- `org.nspasteboard.AutoGeneratedType`

The frontmost app name and bundle id are stored as the source; `[clipboard]
ignore_apps` can skip entries by either value. Copying the same hash again only
updates `last_copied_at`. Pinned items are never pruned.

When the daemon is not running, the rest of the TUI still works. The clipboard
view shows that the daemon is not running and how to start it
(`termcast daemon install` or `termcast daemon` foreground).

The daemon's Unix socket is `$TMPDIR/termcast.sock` with a simple line protocol:
`ping` → `pong`, `record` → reads the current clipboard immediately,
`refresh-apps` → rescans and updates the app index cache.

### Exchange rates

Currency conversion reads the SQLite rate cache. The daemon refreshes rates from
Frankfurter every 6 hours:

- Source: <https://api.frankfurter.dev/v1/latest?base=USD>
- Data: European Central Bank reference rates published by the open-source
  [Frankfurter](https://frankfurter.dev) project; the endpoint requires no API
  key.
- Usage: one request at daemon start and then every 6 hours, with a small body
  cap and timeout. Refer to Frankfurter and ECB documentation for their data
  terms.

If the daemon is not running and the rate cache is empty, the TUI starts one
non-blocking background refresh on startup so conversions still work after a
few moments; the TUI never blocks input on the network. `100usd` converts
primary → secondary, `710cny` and `300jpy` convert to primary, and `3usd to jpy`
uses the explicit target. Defaults are `[currency] primary = "USD"`,
`secondary = "CNY"`.

### oo and lo

- `[integrations] oo = "oo"` runs `oo --print <input>` asynchronously after a
  120 ms debounce, shows the resolved target in the preview pane, and runs
  `oo <input>` on Enter in the `--cwd` directory. If oo is missing or cannot be
  run, the source is hidden silently.
- `[integrations] lo = "lo"` enters the `lo ` view, runs `lo --json`, and shows
  ports, framework, repository/branch/worktree and uptime. Enter opens the URL
  with `open`; the Action Panel offers Kill (`lo kill --pid <pid>`), Force Kill
  (`lo kill --pid <pid> -9`) and Copy URL, and the list refreshes after a kill.
  When two servers share a port on different hosts, the row title shows the
  listening host and the list puts the current repository first. The
  command can be a mock script that prints the schema-version-1 JSON fixture,
  for example:

```toml
[integrations]
oo = "oo"
lo = "/path/to/mock-lo"
```

The configured value is executed as the program path; if you need extra
arguments, point it at an executable wrapper script instead.

### File search

`[files] sources = ["spotlight"]` uses `mdfind -name <query>`. Set
`sources = ["scan"]` to walk `scan_dirs` instead. Queries shorter than 2 runes
do nothing; in the files view input is debounced 80 ms and the previous search's
context is canceled. Directories named `.git`-style hidden directories,
`node_modules` and `vendor` are skipped in scan mode.

### Emoji data

The embedded dataset in `internal/emoji/data/emoji.json` is generated from
[emojibase-data](https://github.com/milesj/emojibase) v18.0.0 (MIT) English and
Chinese data plus GitHub/emojibase shortcodes. Chinese labels and tags come from
Unicode CLDR annotations distributed by emojibase. The emojibase license text is
kept in `internal/emoji/data/LICENSE`; see `THIRD_PARTY_NOTICES.md`.

The interface is English-first: labels, previews and action names are shown in
English, while Chinese keywords, app names and aliases remain searchable.
Built-in aliases for `🥹` include the Chinese keywords 感动 and 破防 because the
CLDR zh tags alone do not include 感动. Add or extend aliases in config:

```toml
[emoji.aliases]
"🥹" = ["touched", "感动", "破防"]
"😀" = ["grin", "开心怪"]
```

### Snippets

One TOML file per snippet in `~/.config/termcast/snippets/`:

```toml
title = "Greeting"
description = "Greeting with a name"
keywords = ["hi", "hello"]
content = "Hi {argument name=\"Name\"}! Today is {date:2006/01/02}."
```

Template variables:

- `{date}`, `{time}`, `{datetime}` with an optional Go time layout after `:`,
  for example `{date:2006/01/02}` or `{time:15:04:05}`
- `{clipboard}` — current pasteboard text
- `{cursor}` — removed in copy mode
- `{argument name="…"}` / `{input}` — prompt for each unique argument before
  expanding; arguments are filled in prompt order

### Script Commands

Executable files in `[scripts] dirs` (default
`~/.config/termcast/scripts`) are scanned at the top level of each directory.
Any language works. Metadata is read from the leading comment block:

```sh
#!/bin/bash
# @termcast.title Open Project
# @termcast.description Open a project in the editor
# @termcast.mode inline
# @termcast.icon 📁
# @termcast.argument1 { "type": "text", "placeholder": "Project name" }
echo "result"
```

Modes: `silent` (default; exits after success, shows errors in the status bar),
`inline` (shows the first output line as a copyable result row) and
`fullOutput` (full-screen scrollable output, `Esc` returns). Declared arguments
are prompted in order and passed as positional arguments; the script runs in the
effective cwd.

Two ready-to-use examples live in `examples/scripts/` (plain Script Commands,
separate from any plugin SDK examples): `git-branch.sh` copies the current Git
branch or short commit in `inline` mode, and `timestamp.sh` prompts for an
optional `strftime` format. Copy them to `~/.config/termcast/scripts/` or add
the checkout's `examples/scripts` directory to `[scripts] dirs`; scripts must
stay executable.

### Plugins (SDK v1)

Plugin manifests are top-level TOML files in `[plugins] dirs` (default
`~/.config/termcast/plugins`). A manifest declares a display name, an executable
command and args, and a mode: `root` contributes to root search, `prefix` adds a
prefix view, and `both` does both.

```toml
name = "Demo"
command = "python3"
args = ["~/.config/termcast/plugins/demo.py"]
mode = "both"
prefix = "demo"
timeout_ms = 3000
```

Each plugin runs as one persistent child process over JSON Lines stdio.
termcast sends `query`, `preview` and `invoke` requests; the plugin returns
items with a title, subtitle, searchable text, text preview, local image path
(`png`, `jpg`, `jpeg` or `gif`) and actions. Actions can declare ordered
parameters: termcast collects values with the existing argument prompt and
sends them keyed by parameter name. Plugin results from root search and prefix
views use the normal ranking, action panel and inline image preview path. Slow
requests time out, stale queries are canceled and plugin crashes or protocol
errors are shown in the status bar without taking down the TUI.

The protocol reference is [`docs/plugin-sdk.md`](docs/plugin-sdk.md). To try the
runnable example:

```sh
mkdir -p ~/.config/termcast/plugins
cp examples/plugins/demo.py examples/plugins/demo.toml ~/.config/termcast/plugins/
termcast
```

## Configuration

Default path: `~/.config/termcast/config.toml`. A missing file uses defaults.
Unknown keys are ignored; invalid values produce a clear error.

```toml
[general]
cwd_from_terminal = true

[currency]
primary = "USD"
secondary = "CNY"

[clipboard]
max_items = 1000
max_age_days = 30
max_image_cache_mb = 500
ignore_apps = []
paste_on_enter = false

[files]
sources = ["spotlight"]      # spotlight | scan
scan_dirs = ["~/code"]

[scripts]
dirs = ["~/.config/termcast/scripts"]

[plugins]
dirs = ["~/.config/termcast/plugins"]

[integrations]
oo = "oo"
lo = "lo"

[keys]
action_panel = "ctrl+k"
quit = "ctrl+q"

[prefixes]
app = "app"
clipboard = "clip"
files = "file"
emoji = "emoji"
snippets = "snip"
scripts = "script"
system = "sys"
lo = "lo"
shell = ">"

[emoji.aliases]
"🥹" = ["touched", "soft"]

[aliases]
"bundle:com.mitchellh.ghostty" = ["terminal", "term"]
"script:/Users/me/.config/termcast/scripts/deploy" = ["ship"]

[ranking]
context = true
context_boost = 10
alias_boost = 10
```

Local paths:

| Purpose | Path |
| --- | --- |
| Config | `~/.config/termcast/config.toml` |
| Scripts | `~/.config/termcast/scripts/` |
| Plugins | `~/.config/termcast/plugins/` |
| Snippets | `~/.config/termcast/snippets/` |
| SQLite | `~/Library/Application Support/termcast/termcast.db` |
| Image cache | `~/Library/Application Support/termcast/clipboard/` |
| Socket | `$TMPDIR/termcast.sock` |
| Daemon log | `~/Library/Logs/termcast/daemon.log` |

## Terminal recipes (Quick Terminal)

termcast itself never creates a window or registers a global hotkey. The idea is:
global hotkey → open a temporary terminal surface running `termcast --cwd <path>`
→ on action or `Ctrl+Q`, termcast exits and the surface closes, returning to your
shell.

These recipes are starting points, not an automatic installer. On this machine
I only checked the installed CLI/config surface (`tmux 3.6a` has `display-popup`,
Ghostty 1.4.0 exposes `quick-terminal-*` and `command` config keys); interactive
hotkey behavior still needs a quick manual check in your terminal setup. Kitty's
Homebrew wrapper on this machine pointed at a missing app bundle, and WezTerm and
iTerm2 are not installed here.

Ghostty and Rex each expose only one quick terminal instance, and its toggle
shortcut does not take a per-shortcut startup command. Recipes that make the
quick terminal launch termcast therefore dedicate that terminal's quick terminal
to termcast. If you want a normal-shell quick terminal as well, keep it in
another terminal (for example Rex for shell and Ghostty for termcast).

A shell alias is the smallest manual entry point for a normal shell or for a
quick terminal that stays a shell:

```sh
alias tc='termcast --cwd "$PWD"'
```

**tmux (universal fallback)**

Inside tmux, add to `~/.tmux.conf`:

```tmux
bind -n F12 display-popup -E -w 80% -h 70% -d "#{pane_current_path}" "termcast --cwd '#{pane_current_path}'"
```

`display-popup -E` closes the popup when termcast exits and returns to the
original pane. You can also run it directly from a quick terminal that lives in
tmux:

```sh
tmux display-popup -E -w 80% -h 70% "termcast --cwd \"$PWD\""
```

**Ghostty**

Ghostty supports a quick terminal global keybind and a `command` config key.
Set a quick terminal key in `~/.config/ghostty/config`:

```conf
# Example global keybind; use your preferred key
keybind = global:cmd+grave_accent=toggle_quick_terminal
quick-terminal-position = top
```

To run termcast immediately in a new surface, point the profile/surface
`command` at the binary (`command = /full/path/to/termcast`). That makes every
new Ghostty surface run termcast. For a quick terminal dedicated to termcast
while normal Ghostty windows keep your shell, a custom shell startup hook can
check the `GHOSTTY_QUICK_TERMINAL=1` environment variable Ghostty sets on quick
terminal surfaces and `exec termcast --cwd "$PWD"` only there. This still uses
Ghostty's only quick terminal, so use another terminal's quick terminal for the
normal shell. If you want to keep the quick terminal as a shell, use the `tc`
alias above instead. Check `ghostty +show-config --default` for your installed
version's exact quick-terminal command options.

**Rex**

Rex records its quick terminal shortcut under Settings > Interface > Quick
Terminal (also stored in
`~/Library/Application Support/com.superlogical.rex/Shortcuts/shortcuts.json`).
It keeps a single quick terminal session and has no per-shortcut startup command.
Keep Rex's quick terminal for your shell and run the `tc` alias inside it. For a
termcast-only quick terminal surface, use another terminal's quick terminal, or
run `termcast --cwd "$PWD"` in a dedicated Rex tab/window.

**Kitty**

Kitty can be launched in single-instance mode with a temporary tab/window. Bind
a hotkey in your window manager/Hammerspoon/Karabiner to:

```sh
kitty --single-instance --title termcast termcast --cwd "$PWD"
```

If you use kitty's quick-access terminal, configure it as a separate tab/surface
that runs `termcast --cwd "$PWD"`; verify the flag/action names against your
Kitty version. (Kitty was not installed properly on this machine, so this recipe
is unverified.)

**WezTerm**

Use WezTerm's CLI/Lua API to spawn a temporary tab or window in the active
workspace and close it on exit:

```sh
wezterm cli spawn --new-window --cwd "$PWD" -- termcast --cwd "$PWD"
```

For a quick-terminal-like popup, bind a WezTerm key to spawn a new tab with the
same command and close it when the process exits. Adjust to the WezTerm version
you run (WezTerm is not installed on this machine).

**iTerm2**

Use a Hotkey Window profile and a small AppleScript/Python API script to open a
temporary tab with the profile, running termcast in the current directory. An
AppleScript starting point:

```sh
osascript -e 'tell application "iTerm2" to tell current window to create tab with default profile command "termcast --cwd \"$PWD\""'
```

Closing the tab after termcast exits returns to the previous shell. (iTerm2 is
not installed on this machine; verify the dictionary syntax with your version.)

For terminals that cannot open a temporary tab, the fallback is to run
`termcast --cwd "$PWD"` only while your shell is idle at its prompt.

## v1 Notes and Limitations

- macOS + cgo is the supported build target for this initial version. A Linux
  build is kept as a clear-error fallback for discovery/daemon pieces.
- Clipboard image previews and app icons use Bubble Tea v2's image rendering:
  Kitty graphics in Ghostty and Kitty, iTerm2 inline images in iTerm2 and
  WezTerm, Sixel where supported, and half-block cells everywhere else. The
  screenshot harness captures the half-block path; the Kitty upload path was
  verified through a PTY probe with simulated terminal replies. A visual check
  in a live Ghostty quick terminal is still on the manual list.
- The UI is English-first; Chinese keywords, localized app names and aliases
  still match in search.
- `{cursor}` in snippets is removed in copy mode; cursor positioning after paste
  is not implemented. `paste_on_enter` and the clipboard **Paste** action require
  macOS Accessibility permission for System Events.
- `Ctrl+K` opens the Action Panel (the spec also mentioned Ctrl+K/Ctrl+J as
  navigation aliases; here navigation is `↑/↓`, `Ctrl+P/N/J`). `Ctrl+Q` is the
  configurable quit key; `Esc` returns to the root view but does not exit.
- Prefix views require a trailing space (`clip `, `file `, `emoji `, `lo `,
  `> `, …).
- Shell mode keeps one persistent PTY session alive in the background while
  you use other termcast views. `Esc` at an idle shell prompt or `Ctrl+]`
  anywhere detaches without closing it; `Esc` while a foreground job is active
  is forwarded to that job. `exit` closes the shell. Closing termcast closes
  the shell as well.
- System lock uses System Events and needs Accessibility permission. Bluetooth
  toggling requires `blueutil` (`brew install blueutil`); if missing, the error
  explains the install. Wi-Fi uses `networksetup`.
- Scripts are scanned one directory level deep and run in the effective cwd.
- Plugins are unsandboxed persistent subprocesses. Plugin manifests are read at
  TUI startup, request timeouts are per manifest, and conflicting plugin
  prefixes are reported in the status bar while other sources keep working.
- The chatty fallback rate refresh happens only when the cache is empty and the
  daemon was not detected at startup.
- Quick-terminal recipes above were checked against CLI/config surfaces where
  possible but not interactively verified in every terminal.

## Development

```sh
make check    # gofmt check, go vet ./..., go test ./..., build
go test ./... # unit tests alone
```

The emoji dataset can be regenerated from the four emojibase-data v18.0.0 JSON
files listed in `hack/gen-emoji.py`:

```sh
python3 hack/gen-emoji.py /path/to/emojibase-json-dir > internal/emoji/data/emoji.json
```

## License

termcast is licensed under the MIT License. See [`LICENSE`](LICENSE).
Copyright (c) 2026 froQ. Third-party notices are in `THIRD_PARTY_NOTICES.md`.
