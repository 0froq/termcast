---
title: Changelog
description: Notable changes in termcast.
order: 3
---

## 0.1.5

- Clipboard history now stays in chronological order (pinned first, then most recent first). Usage and favorite boosts no longer reorder the list, and filtering keeps that order.
- Pressing `Enter` on a clipboard item now pastes it into the focused input field of the previous app: termcast writes the item to the pasteboard, hides Rex Quick Terminal, and sends `Cmd+V`. `Copy` remains in the action panel and still closes Quick Terminal.
- Clipboard PNGs no longer get the bogus gamma 2.2 `gAMA` chunk from macOS re-encoding, so images copied back from `clip ` keep their original colors.

## 0.1.4

- Added built-in support for oo arguments. [oo](https://github.com/trimwork/oo) is a small terminal opener that resolves shorthands such as `:3000`, `owner/repo#225` and `src/app.ts:42` to a URL, file or command. termcast embeds the oo resolver from `github.com/trimwork/oo` v0.1.0, so these arguments work directly in the root search and the `oo` command no longer needs to be installed. It reads `~/.config/oo/config.toml`. Command rules ask for confirmation before running, and `oo = ""` under `[integrations]` disables the resolver.
- Opening Rex from termcast now hides Rex Quick Terminal before raising Rex's main window, so the main window keeps focus.

## 0.1.3

- Added dot action mode: type `.` after an exact item match to open its actions, filter by action ID and press `Enter` to run one. Spaces are ignored when matching and the item name renders as a prefix badge with its proper casing and trailing `.`.
- Added mouse navigation across list views and shell mode: click to select, double-click to run, wheel to move through lists or scroll shell history, and forward mouse events to shell programs that enable mouse reporting. Alternate-screen programs without mouse reporting receive wheel events as Up/Down keys.
- Shell now renders Kitty and Sixel inline images when the outer terminal supports image rendering.
- Selected row foreground styles now apply consistently across title, subtitle, tags and the running indicator.

## 0.1.2

- Persistent shell now renders below the disabled input box and opens with `> ` by default (`shell = " "` switches to a single Space). `Esc` and `Ctrl+]` keep the session alive, and focus changes reset an idle shell to the launcher while a running foreground program keeps the shell view.
- Added the `pin ` prefix to show the full launcher list; `Enter` pins or unpins the selected entry, clears the pin query and stays in pin mode. Pinned entries show `★`, rank first with no query and in search, and persist in SQLite.
- System app scanning now follows symlinked apps.

## 0.1.1

- termcast stays open after actions, resets the launcher input after opening items, hides Rex Quick Terminal while opening them, and raises Rex's main window when launching Rex.
- Clipboard URL entries preview Open Graph images with a loading indicator and a 10-minute cache. Preview metadata fields align keys, colons and values, with hanging indents for wrapped values.
- Added `termcast update`, which rebuilds and installs the latest release with `go install`.
- Site: refreshed OG image and social metadata, and added shell and prefix-entry scenes to the hero demo.

## 0.1.0

- First public release of termcast for macOS.
- Launcher features: apps, clipboard history, file search, emoji, snippets, Script Commands, plugins, calculator and converters, system commands, and optional `oo` and `lo` integrations.
- Persistent embedded shell mode (`> `) inside a labelled termcast frame, using your normal `$SHELL` login and interactive config in a PTY.
- Search aliases, context ranking, favorites, Action Panel filtering and app usage-aware ranking.
- TUI with adaptive palette, full-row selection, square input box, inline images and configurable Action Panel and quit keys.
- Quick Terminal setup on the landing page, shell integration for zsh, bash and fish, `termcast doctor`, local installer and `make dist` archives.
- Known limitations: shell mode has no mouse-wheel scrolling or Kitty/Sixel inline images, `Ctrl+Q` is the global quit key and the shell session ends when termcast exits. Prebuilt archives are unsigned and not notarized. Shell integration has been live-tested on zsh only, bash (4+) and fish snippets are untested.

## 0.0.1

- Initial launcher development snapshot.
