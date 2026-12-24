---
title: Changelog
description: Notable changes in termcast.
order: 3
---

## Unreleased

- Known shell-mode limits: the embedded terminal does not support mouse wheel scrolling (use `PgUp`/`PgDn`) or Kitty/Sixel inline images from shell tools, `Ctrl+Q` is the global quit key, and the shell session ends when termcast exits.
- Fixed the TUI palette not repainting fully after the system or terminal switches between light and dark themes.
- Release notes: prebuilt archives are unsigned and not notarized (no Apple Developer account); use `go install`, `make install`, or build from source. Shell integration is live-tested on zsh only; bash (4+) and fish snippets are untested.

- Added the MIT `LICENSE` and a checkout installer `scripts/install.sh` (`make install`) with optional zsh integration and uninstall.
- Added ready-to-use Script Command examples in `examples/scripts/`.
- Added `termcast doctor` and `make dist` release tarballs with checksums.
- Added favorites/pinning in the action panel, pinned ranking, and live action
  filtering.
- Added the `> ` persistent embedded shell mode inside a square labelled termcast frame, using your normal `$SHELL` login and interactive config in a PTY; `Esc` leaves only when the shell prompt is idle and `Ctrl+]` returns to termcast without closing the session. Added configurable `keys.quit` (default `Ctrl+Q`) for exiting termcast instead of `Esc`.
- Added app icon previews and restored clipboard image previews through Bubble Tea v2's image pipeline.
- Updated app previews to show only bundle id and path.
- Hid hidden installer folders and nested helper app bundles from app search.
- Applied app usage to the Open With picker and live re-ranking.
- Added zsh, bash and fish space-trigger shell integration (`termcast shell install`); Bash 4+ is required for its readline hook.
- Removed the `{cursor}` snippet placeholder and simplified the Quick Terminal setup into the landing page.

## 0.1.0

- Initial launcher: apps, calculator and converters, system commands, clipboard history, file search, emoji, snippets, script commands, oo and lo integrations.
- Added TUI with adaptive palette, full-row selection, square input box and bar cursor.
- Added macOS daemon, LaunchAgent management, SQLite store, exchange-rate cache and quick terminal recipes.
