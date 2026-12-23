---
title: Changelog
description: Notable changes in termcast.
order: 3
---

## Unreleased

- Added the MIT `LICENSE` and a checkout installer `scripts/install.sh` (`make install`) with optional zsh integration and uninstall.
- Added ready-to-use Script Command examples in `examples/scripts/`.
- Added `termcast doctor` and `make dist` release tarballs with checksums.
- Added favorites/pinning in the action panel, pinned ranking, and live action
  filtering.
- Added `termcast web`, a loopback-only browser terminal using embedded xterm.js and your login shell configuration. It renders app icons and clipboard images with the iTerm2 inline image protocol and uses a 1.0 line height.
- Added app icon previews and restored clipboard image previews through Bubble Tea v2's image pipeline.
- Updated app previews to show only bundle id and path.
- Hid hidden installer folders and nested helper app bundles from app search.
- Applied app usage to the Open With picker and live re-ranking.

## 0.1.0

- Initial launcher: apps, calculator and converters, system commands, clipboard history, file search, emoji, snippets, script commands, oo and lo integrations.
- Added TUI with adaptive palette, full-row selection, square input box and bar cursor.
- Added macOS daemon, LaunchAgent management, SQLite store, exchange-rate cache and quick terminal recipes.
