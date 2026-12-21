---
title: Quick terminal recipes
description: Manual recipes for wiring termcast into terminal quick terminals and shell aliases.
order: 2
---

termcast does not install terminal configurations for you. These recipes are starting points. Ghostty and Rex each expose a single quick terminal instance and no per-shortcut startup command, so a recipe that launches termcast from a quick terminal dedicates that terminal's quick terminal to termcast. Keep a normal quick terminal in another terminal app if you want both.

## Shell alias

The smallest entry point for a normal shell or a quick terminal that stays a shell:

```sh
alias tc='termcast --cwd "$PWD"'
```

Run `tc` in the shell to enter termcast in the current directory.

## Ghostty

Add a global quick terminal key in `~/.config/ghostty/config`:

```conf
keybind = global:cmd+grave_accent=toggle_quick_terminal
quick-terminal-position = top
```

For a quick terminal dedicated to termcast, point `command` at the binary:

```conf
command = /full/path/to/termcast
```

That makes every new Ghostty surface run termcast. To keep normal Ghostty windows on your shell, a custom shell startup hook can check `GHOSTTY_QUICK_TERMINAL=1` (set by Ghostty on quick terminal surfaces) and `exec termcast --cwd "$PWD"` only there. It still uses Ghostty's only quick terminal, so host the normal shell quick terminal elsewhere.

Check `ghostty +show-config --default` for the exact options in your Ghostty version.

## Rex

Rex records its quick terminal shortcut under Settings > Interface > Quick Terminal. It keeps one persistent quick terminal session and has no per-shortcut startup command. Keep the quick terminal as your shell and run `tc` inside it, or run `termcast --cwd "$PWD"` in a dedicated Rex tab or window.

## tmux

Use a popup that closes when termcast exits:

```tmux
bind -n F12 display-popup -E -w 80% -h 70% -d "#{pane_current_path}" "termcast --cwd '#{pane_current_path}'"
```

Or from a shell inside tmux:

```sh
tmux display-popup -E -w 80% -h 70% "termcast --cwd \"$PWD\""
```

## Kitty, WezTerm and iTerm2

Kitty can open a single-instance window with termcast:

```sh
kitty --single-instance --title termcast termcast --cwd "$PWD"
```

WezTerm can spawn a temporary window:

```sh
wezterm cli spawn --new-window --cwd "$PWD" -- termcast --cwd "$PWD"
```

iTerm2 can use a Hotkey Window profile running `termcast --cwd "$PWD"`. Verify the action names against your installed terminal version.

## Browser terminal

If you want a local browser tab instead of a terminal quick window:

```sh
termcast web
```

It starts a loopback-only server with an embedded xterm.js terminal and runs termcast through your login shell config.
