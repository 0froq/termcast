---
title: Changelog
description: Notable changes in termcast.
order: 3
---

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
