---
title: Changelog
description: Notable changes in termcast.
order: 3
---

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
