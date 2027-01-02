<h1 align="center">
  <img src="site/public/icon.svg" width="24" height="24" alt="termcast"> termcast
</h1>

<p align="center">
  <a href="https://termcast.froq.me"><img src="https://badgen.net/badge/site/termcast.froq.me/333333?labelColor=cccccc" alt="Website"></a>
  <img src="https://badgen.net/badge/platform/macOS/333333?labelColor=cccccc" alt="Platform">
  <a href="https://github.com/0froq/termcast/stargazers"><img src="https://badgen.net/github/stars/0froq/termcast?color=333333&labelColor=cccccc&icon=star" alt="Stars"></a>
  <a href="LICENSE"><img src="https://badgen.net/badge/license/MIT/333333?labelColor=cccccc" alt="License"></a>
</p>

A terminal-native macOS launcher that stays open, with a persistent shell inside.

## Preview

![termcast search overview](site/public/screens/01-overview.png)

## What it is

termcast turns a terminal Quick Terminal into a fast, keyboard-first launcher.
Press one hotkey, type a query, and run an action without leaving the terminal.

It searches apps, clipboard history, files, emoji, snippets, Script Commands and plugins.
It also handles calculator, currency and unit conversions, system commands, and an optional `lo` integration.
[oo](https://github.com/trimwork/oo) is a small terminal opener from the same project. It turns shorthands such as `:3000`, `owner/repo#225` and `src/app.ts:42` into a URL, file, or command. termcast has the oo resolver built in, so these arguments work directly in the root search and the `oo` command does not need to be installed. A colon followed by a non-numeric name, such as `:my-repo`, `:my-repo@my-worktree`, or `:my-repo@main`, resolves a localhost dev server through `lo`. If you want only the terminal opener without the launcher, use `oo` on its own.

Type `> ` at the launcher to open a persistent shell below the disabled input box.
To open it with a single Space instead, set `shell = " "` under `[prefixes]`.
The shell runs your normal `$SHELL` as a login interactive shell in a PTY, so aliases, functions, prompt, cwd, exported variables, history and interactive programs work like your outer terminal.
`Esc` at an idle shell prompt returns to the launcher without closing the shell.
`Esc` inside a foreground program is sent to that program instead.
`Ctrl+]` always returns to the launcher without closing the shell.
The mouse wheel scrolls shell history, and mouse clicks, drags and wheel events are forwarded to foreground programs that enable mouse reporting. Alternate-screen programs without mouse reporting receive wheel events as Up/Down keys. Shell programs can also display Kitty and Sixel inline images when the outer terminal supports image rendering.
`exit` closes the shell.

Measured across repeated idle runs, termcast uses about 25–40 MB RAM and 0% CPU.
With the persistent shell open it stays under 45 MB total.

## Install

Build from source on macOS with Go 1.26 or newer and Xcode command line tools (cgo):

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

From a checkout:

```sh
make install
```

`make install` runs `scripts/install.sh`, which builds the binary and installs it to `~/.local/bin` by default.
Run `scripts/install.sh --help` for `--prefix`, `--bin-dir`, `--no-shell` and uninstall options.
Run `termcast doctor` to check config, SQLite store, daemon, LaunchAgent, system commands and the terminal environment.
Run `termcast update` to rebuild and install the latest release with `go install`. It needs Go 1.26 or newer and Xcode command line tools.

Prebuilt archives from GitHub Releases are unsigned and not notarized, so macOS Gatekeeper may block them.
Building from source is the supported path for now.

## Quick Terminal

Rex keeps one persistent Quick Terminal session.
Open Rex's Quick Terminal once, run `termcast`, and leave it open.
Set the Quick Terminal toggle shortcut in Rex Settings > Interface > Quick Terminal, for example to `cmd+space`.
One shortcut now shows and hides the resident termcast.

Inside termcast, type `> ` at the launcher for shell work.
Other terminals expose their own Quick Terminal settings. Keep termcast running in that surface and bind its toggle as usual.

## Use

The main input accepts ordinary queries, prefixes, calculations and snippets.

| Prefix | View |
| --- | --- |
| `clip ` | Clipboard history |
| `file ` | File search |
| `emoji ` | Emoji search |
| `app ` | Applications |
| `sys ` | System commands |
| `snip ` | Snippets |
| `script ` | Script Commands |
| `lo ` | Local dev servers |
| `> ` | Persistent shell |
| `pin ` | Pin entries |

Prefixes are configurable under `[prefixes]` and matched case-insensitively.
A trailing space is required so ordinary words like `clippy` do not trigger a view.
The shell prefix defaults to `>`; set `shell = " "` to trigger it with a single leading Space.
Each prefix view also appears as a `VIEW` result in the root list.
Type `pin ` to show the full launcher list and press `Enter` to pin or unpin the selected entry.
Type `.` after an exact item match to open its actions. Spaces are ignored in the item name and query, and the matched item name is shown as a prefix badge with its proper casing and a trailing `.`. The list shows lowercase action IDs with spaces and punctuation removed; type to filter them and press `Enter` to run one. For example, `grokbot.` opens Grok Bot's actions and `grokbot.quit` quits it.

| Key | Action |
| --- | --- |
| `↑` / `↓`, `Ctrl+P` / `Ctrl+N` / `Ctrl+J` | Move selection |
| `Enter` | Run the selected action |
| `Ctrl+K` (configurable via `[keys] action_panel`) | Open the Action Panel |
| `Esc` | Return to the root view |
| `Ctrl+Q` (configurable via `[keys] quit`) | Exit termcast |
| `Ctrl+C` | Exit from the launcher. Forwarded to the shell in shell mode |
| `Backspace` on empty input | Return to the root view |

In list views, click selects a row, double-click runs it, and the mouse wheel moves the selection.
Tracked actions re-rank results in place.
The Action Panel lists secondary actions, filters them as you type, and includes **Pin to top** / **Unpin from top**.
Pinned items are stored in SQLite, appear at the top when the query is empty, and rank above other matches.

Search aliases and context ranking are configured under `[aliases]` and `[ranking]`.
See the [docs](https://termcast.froq.me/docs/usage) for the full reference.

## Extend

- **Snippets**: TOML files in `~/.config/termcast/snippets/` with `{date}`, `{time}`, `{datetime}`, `{clipboard}`, `{argument name="…"}` and `{input}` placeholders.
- **Script Commands**: executable files in `~/.config/termcast/scripts/` using `# @termcast.*` metadata, with `silent`, `inline` and `fullOutput` modes. Ready-to-use examples live in [`examples/scripts/`](examples/scripts/).
- **Plugins (SDK v1)**: persistent JSON Lines plugins in `~/.config/termcast/plugins/`. See [`docs/plugin-sdk.md`](docs/plugin-sdk.md) and [`examples/plugins/`](examples/plugins/).
- **Config**: `~/.config/termcast/config.toml`. A missing file uses defaults. Full options are in the [usage docs](https://termcast.froq.me/docs/usage).

## Develop

```bash
make build
make check
make dist
```

`make check` runs gofmt, `go vet`, `go test ./...` and a build.
The site lives under `site/`:

```bash
cd site
pnpm install --frozen-lockfile
pnpm check
pnpm generate
```

## Release

Release notes are generated from Conventional Commits since the previous tag. Preview them without changing files:

```bash
make release-notes VERSION=0.2.0
```

Pass `ARGS=--write` to save them to `.github/release-notes/v0.2.0.md`. Review and commit that file before tagging `v0.2.0` and pushing it. The release workflow uses the committed notes file when present, otherwise generates notes from commits since the previous tag, and appends Thanks and New contributors sections.

Open issues labeled `release-gate` block stable releases, and `release-gate-prerelease` blocks prerelease tags, while any `- [ ]` task in their body is unchecked. Issues are matched to the tag's `major.minor` milestone line; an issue without a milestone applies to every line. Close the issue or check every item before tagging.

## Notes

- macOS with cgo is the supported build target. A Linux build is kept as a clear-error fallback for discovery and daemon pieces.
- Shell integration (`termcast shell install`) supports zsh, bash and fish.
  Only the zsh space trigger has been live-tested.
  Bash 4+ is required for its readline hook. macOS's bundled Bash 3.2 is unsupported.
- The embedded shell supports standard text, ANSI sequences, mouse input, and Kitty/Sixel inline images when the outer terminal supports image rendering.
  `Ctrl+Q` is the global quit key, and the shell session ends when termcast exits.
- `paste_on_enter` and the clipboard **Paste** action require macOS Accessibility permission for System Events.
- Clipboard image previews and app icons use Bubble Tea v2 image rendering. The half-block path is covered by the screenshot harness. Kitty graphics were verified through a PTY probe, not a live graphical terminal check.
- System lock uses System Events and needs Accessibility permission. Bluetooth toggling requires `blueutil`.

## Contact

Email: [sayhola@froq.me](mailto:sayhola@froq.me)
GitHub: [@0froq](https://github.com/0froq)

## Acknowledgements

- [fzf](https://github.com/junegunn/fzf). Fuzzy matching and ranking algorithm in `internal/fuzzy`.
- [emojibase](https://github.com/milesj/emojibase) and Unicode CLDR. Emoji dataset and Chinese annotations in `internal/emoji/data`.
- [Charmbracelet](https://github.com/charmbracelet). Bubble Tea v2, Lip Gloss v2 and Bubbles v2.
- [froq/ui](https://github.com/0froq/ui). Site components and design tokens.
- Full notices are in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Star History

[![Star History Chart](https://api.star-history.com/chart?repos=0froq/termcast&type=date&legend=bottom-right)](https://www.star-history.com/?repos=0froq%2Ftermcast&type=date&legend=bottom-right)

## License

termcast's own code is released under the [MIT License](LICENSE).

These parts keep their own licenses:

- Emoji data in [`internal/emoji/data/`](internal/emoji/data/) comes from emojibase-data v18.0.0 under the MIT License (Copyright 2017–2019 Miles Johnson). Chinese labels and tags come from Unicode CLDR annotations. See [`internal/emoji/data/LICENSE`](internal/emoji/data/LICENSE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
- The fuzzy matching algorithm in [`internal/fuzzy/`](internal/fuzzy/) comes from fzf v0.76.0 under the MIT License (Copyright 2013–2026 Junegunn Choi). See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
- Go dependencies in [`go.mod`](go.mod) retain their own licenses, including MIT, BSD and ISC licenses for Charmbracelet Bubble Tea, Lip Gloss and Bubbles, `BurntSushi/toml`, `howett.net/plist` and `modernc.org/sqlite`.
- The vendored UI library in [`site/vendor/ui/`](site/vendor/ui/) is `@froq/ui` under the MIT License. Site fonts Geist, Geist Mono and Instrument Serif are SIL OFL 1.1 dependencies.
