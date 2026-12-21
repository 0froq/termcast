---
title: Quick Terminal 配方
description: 手动把 termcast 接入终端 Quick Terminal 和 shell alias 的思路。
order: 2
---

termcast 不会自动改写终端配置。下面是可以自己调整的配方。Ghostty 和 Rex 都只提供一个 quick terminal 实例，也没有针对单个快捷键的启动命令，所以让 quick terminal 启动 termcast 的配方会把那个终端的 quick terminal 专供 termcast。如果需要同时保留普通 quick terminal，可以在另一个终端里保留它。

## Shell alias

普通 shell 或保留为 shell 的 quick terminal 里，最小的入口是：

```sh
alias tc='termcast --cwd "$PWD"'
```

在 shell 中运行 `tc` 即可在当前目录进入 termcast。

## Ghostty

在 `~/.config/ghostty/config` 中添加快捷键：

```conf
keybind = global:cmd+grave_accent=toggle_quick_terminal
quick-terminal-position = top
```

如果希望 quick terminal 专门启动 termcast，可以把 `command` 指向二进制：

```conf
command = /full/path/to/termcast
```

这样所有新的 Ghostty surface 都会运行 termcast。如果想让普通 Ghostty 窗口保持 shell，可以在 shell 启动文件中检查 `GHOSTTY_QUICK_TERMINAL=1`，只在 quick terminal 中 `exec termcast --cwd "$PWD"`。这仍然只使用 Ghostty 的唯一 quick terminal，普通 shell 的 quick terminal 需要放到其他终端里。

可以用 `ghostty +show-config --default` 查看当前版本的配置项。

## Rex

Rex 在 Settings > Interface > Quick Terminal 里记录 quick terminal 快捷键。它只有一个持久 quick terminal 会话，也没有按快捷键区分的启动命令。可以把 quick terminal 留作普通 shell，在里运行 `tc`；或者在专用的 Rex tab 或窗口里运行 `termcast --cwd "$PWD"`。

## tmux

使用一个 termcast 退出后自动关闭的 popup：

```tmux
bind -n F12 display-popup -E -w 80% -h 70% -d "#{pane_current_path}" "termcast --cwd '#{pane_current_path}'"
```

或者在 tmux 的 shell 里直接运行：

```sh
tmux display-popup -E -w 80% -h 70% "termcast --cwd \"$PWD\""
```

## Kitty、WezTerm 和 iTerm2

Kitty 可以打开 single-instance 窗口：

```sh
kitty --single-instance --title termcast termcast --cwd "$PWD"
```

WezTerm 可以打开临时窗口：

```sh
wezterm cli spawn --new-window --cwd "$PWD" -- termcast --cwd "$PWD"
```

iTerm2 可以使用 Hotkey Window profile 运行 `termcast --cwd "$PWD"`。具体动作名请按安装的终端版本确认。

## 浏览器终端

如果更想要本机浏览器标签页：

```sh
termcast web
```

它启动只监听 loopback 的本地服务，内嵌 xterm.js，并通过登录 shell 配置运行 termcast。
