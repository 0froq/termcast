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
  (capped at 20) and a 7-day recency bonus. The Open With app picker shares app
  usage, and a tracked action re-ranks the current list in place while keeping
  the selection on the same item.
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
go install github.com/0froq/termcast@latest
```

From a checkout:

```sh
make build          # builds ./termcast
make check          # gofmt check, go vet, go test, build
```

A Homebrew formula is not included in this initial version; `go install` or
`make build` is supported.

## Interface design

- A single-column, full-height canvas: slim header with the active mode and
  result position, a square-cornered input box with a thin bar cursor, and a
  pinned status bar with key hints.
- On wide terminals (96+ columns) the list and preview sit side by side with a
  subtle gutter; narrower terminals stack them with a divider.
- Rows carry compact source tags (`APP`, `CALC`, `FX`, `CLIP`, `LO`, …) and
  right-aligned subtitles. The selected row is highlighted across its full
  width with a slate background and a blue side marker; tags are plain text,
  not colored pills.
- Previews have a small header, a rule, and styled `Label: value` metadata.
  App candidates show their app icon and clipboard image items render the
  image through the terminal's image protocol. Overlays (actions, confirmations,
  argument prompts, app picker, script output) use rounded cards.
- One adaptive light/dark palette: a single blue accent, neutral ink and slate
  surfaces, semantic green/amber/red for status only, and no tinted status
  bar background.

## Usage

```text
termcast [--cwd <path>] [--config <file>]
termcast daemon
termcast daemon install|uninstall|status
termcast --version
termcast -h | --help
```

- `termcast` opens the TUI. `--cwd <path>` passes the current tab directory from
  a quick-terminal recipe so `oo` can use repository-local rules (honored when
  `[general] cwd_from_terminal = true`).
- `termcast daemon` runs the background daemon in the foreground.
- `termcast daemon install` writes
  `~/Library/LaunchAgents/com.0froq.termcast.plist`, creates the log directory
  and bootstraps the LaunchAgent with `launchctl`.
- `termcast daemon uninstall` boots it out and removes the plist.
- `termcast daemon status` prints the plist path and whether it is installed
  and loaded.
- `termcast setup` wires quick-terminal integration for Ghostty and Rex plus a
  `tc` shell alias. `--dry-run` prints the changes without writing files.

### Keys

| Key | Action |
| --- | --- |
| `↑` / `↓`, `Ctrl+P` / `Ctrl+N` / `Ctrl+J` | Move selection |
| `Enter` | Run the primary action |
| `Ctrl+K` (configurable via `[keys] action_panel`) | Open the Action Panel |
| `Esc` | Return to the root view; exit from the root view |
| `Ctrl+C` | Exit |
| `Backspace` (empty input) | Return from a subview to the root view |

The Action Panel lists every secondary action for the selected item. For
destructive system commands and clearing clipboard history, pressing `Enter` on
the action asks for a second confirmation; `Esc` cancels.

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

Prefixes are configurable under `[prefixes]`. A trailing space is required so
ordinary queries such as `clippy` are not swallowed by a keyword. `Esc` or
Backspace on an empty input returns to the root view.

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
  with `open`; the Action Panel offers Kill (`lo kill <port>`), Force Kill
  (`lo kill <port> -9`) and Copy URL, and the list refreshes after a kill. The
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

[integrations]
oo = "oo"
lo = "lo"

[keys]
action_panel = "ctrl+k"

[prefixes]
app = "app"
clipboard = "clip"
files = "file"
emoji = "emoji"
snippets = "snip"
scripts = "script"
system = "sys"
lo = "lo"

[emoji.aliases]
"🥹" = ["touched", "soft"]
```

Local paths:

| Purpose | Path |
| --- | --- |
| Config | `~/.config/termcast/config.toml` |
| Scripts | `~/.config/termcast/scripts/` |
| Snippets | `~/.config/termcast/snippets/` |
| SQLite | `~/Library/Application Support/termcast/termcast.db` |
| Image cache | `~/Library/Application Support/termcast/clipboard/` |
| Socket | `$TMPDIR/termcast.sock` |
| Daemon log | `~/Library/Logs/termcast/daemon.log` |

## Terminal recipes (Quick Terminal)

termcast itself never creates a window or registers a global hotkey. The idea is:
global hotkey → open a temporary terminal surface running `termcast --cwd <path>`
→ on action or `Esc`, termcast exits and the surface closes, returning to your
shell.

### Automatic setup

`termcast setup` (or `termcast setup --dry-run` to preview) configures Ghostty
and Rex on macOS:

- **Ghostty**: adds a managed `# >>> termcast >>>` block to the active config
  (`~/.config/ghostty/config` or the legacy Application Support path) with
  `keybind = global:cmd+grave_accent=toggle_quick_terminal`, unless an active
  `toggle_quick_terminal` binding already exists.
- **Rex**: adds a `client.quick_terminal.toggle` binding with `cmd+\`` to
  `~/Library/Application Support/com.superlogical.rex/Shortcuts/shortcuts.json`
  unless one is already configured.
- **Shell** (`zsh`, `bash` or `fish`): adds a managed block to the shell rc with
  `alias tc='<termcast> --cwd "$PWD"'` and quick-terminal hooks. Ghostty sets
  `GHOSTTY_QUICK_TERMINAL=1` inside quick terminals. Rex quick terminals are
  detected through the `quick-terminal` session label using the `rex` CLI from
  `REX_BIN_DIR`. When the hook fires, the shell runs termcast in the current
  directory and exits after termcast returns, so the next hotkey press starts it
  again.

Re-running setup updates the managed blocks in place. Restart Ghostty and Rex
after running it so the new keybindings load.

These recipes are a starting point for the initial version. On this machine I
only checked the installed CLI/config surface (`tmux 3.6a` has `display-popup`,
Ghostty 1.4.0 exposes `quick-terminal-*` and `command` config keys); interactive
hotkey behavior still needs a quick manual check in your terminal setup. Kitty's
Homebrew wrapper on this machine pointed at a missing app bundle, and WezTerm and
iTerm2 are not installed here.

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

`termcast setup` handles this automatically. For a manual setup, Ghostty needs a
quick terminal global keybind in `~/.config/ghostty/config`:

```conf
# Example global keybind; use your preferred key
keybind = global:cmd+grave_accent=toggle_quick_terminal
quick-terminal-position = top
```

To run termcast immediately in a new surface, point the profile/surface
`command` at the binary (`command = /full/path/to/termcast`). That replaces the
shell for every new Ghostty surface. To keep normal Ghostty windows on your
shell, run `termcast setup` instead (it hooks `GHOSTTY_QUICK_TERMINAL=1` in the
shell rc), or type `tc` in the quick terminal. Check
`ghostty +show-config --default` for your installed version's exact
quick-terminal options.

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
  navigation aliases; here navigation is `↑/↓`, `Ctrl+P/N/J`).
- Prefix views require a trailing space (`clip `, `file `, `emoji `, `lo `, …).
- System lock uses System Events and needs Accessibility permission. Bluetooth
  toggling requires `blueutil` (`brew install blueutil`); if missing, the error
  explains the install. Wi-Fi uses `networksetup`.
- Scripts are scanned one directory level deep and run in the effective cwd.
- The chatty fallback rate refresh happens only when the cache is empty and the
  daemon was not detected at startup.
- `termcast setup` covers Ghostty and Rex with managed config blocks and a
  shell rc hook; unit tests exercise the generated script and file edits, and
  `--dry-run` was checked against this machine. The other terminal recipes above
  were checked against CLI/config surfaces where possible but not interactively
  verified in every terminal.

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

No LICENSE file is included yet; repository ownership/license are pending the
owner's decision. Third-party notices are in `THIRD_PARTY_NOTICES.md`.
