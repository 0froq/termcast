---
title: 使用
description: 安装 termcast，了解快捷键、前缀视图和本地浏览器终端。
order: 1
---

## 安装

需要 Go 1.26 或更新版本、Xcode 命令行工具以及 cgo 来编译 macOS 桥接层：

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

从源码构建：

```sh
make build
make check
```

## 启动

```sh
termcast
termcast --cwd /path/to/project
termcast --config /path/to/config.toml
termcast --inline
```

`--cwd` 会把当前目录传给 `oo`，用于读取仓库内的规则。

## 快捷键

| 按键                                      | 行为                     |
| ----------------------------------------- | ------------------------ |
| `↑` / `↓`、`Ctrl+P` / `Ctrl+N` / `Ctrl+J` | 移动选择                 |
| `Enter`                                   | 执行当前动作             |
| `Ctrl+K`                                  | 打开动作面板             |
| `Esc`                                     | 返回根视图；在根视图退出 |
| `Ctrl+C`                                  | 退出                     |

## Shell 集成（zsh）

安装二进制后运行：

```sh
termcast shell install
termcast shell status
termcast shell uninstall
```

`termcast shell install` 会写入 `~/.config/termcast/shell.zsh`，并在 `~/.zshrc` 中加入带标记的配置块。新开 shell 后，输入 `termcast `（带尾随空格）会立刻打开 `termcast --inline`。内联模式把输入显示为一行普通命令行文字，不带边框输入框；保持 16 行面板（终端更矮时取终端高度），提示符靠近底部时会把提示符向上抬升以留出面板空间。退出时清空面板区域。也可以直接运行 `termcast --inline`，不切换到备用屏幕。集成启用后要运行 termcast 的子命令，请在前面加 `command`，例如 `command termcast shell uninstall`。空格触发目前只支持 zsh。

## 前缀视图

输入前缀加空格切换来源：

| 前缀      | 视图         |
| --------- | ------------ |
| `clip `   | 剪贴板历史   |
| `file `   | 文件搜索     |
| `emoji `  | Emoji        |
| `app `    | 应用         |
| `sys `    | 系统命令     |
| `snip `   | 片段         |
| `script ` | 脚本命令     |
| `lo `     | 本地开发服务 |

前缀可以在 `[prefixes]` 中配置，匹配不区分大小写。必须带空格，所以 `clippy` 不会误触发视图。每个前缀视图也会作为 `VIEW` 结果显示在根列表中，回车即可打开该视图。启用的插件也可以声明自己的前缀视图，例如 demo 清单中的 `demo `。

## 插件（SDK v1）

插件清单放在 `[plugins] dirs`（默认 `~/.config/termcast/plugins`）下的顶层 TOML 文件。清单声明 `name`、`command`、可选的 `args`，以及 `mode`（`root`、`prefix` 或 `both`）和可选的 `prefix`。每个启用的插件作为一个常驻 JSON Lines stdio 子进程运行。

```toml
name = "Demo"
command = "python3"
args = ["~/.config/termcast/plugins/demo.py"]
mode = "both"
prefix = "demo"
timeout_ms = 3000
```

termcast 发送 `query`、`preview` 和 `invoke` 请求。候选项包含标题、副标题、可搜索文本、文本预览、本地图片路径（`png`、`jpg`、`jpeg` 或 `gif`）以及动作。动作可以声明有序参数：termcast 按顺序收集输入，并以参数名为键发送给插件。插件候选项复用普通排序、动作面板和内联图片预览。请求有超时，旧查询会取消，插件错误显示在状态栏而不会影响 TUI 其他部分。完整协议参考在 `docs/plugin-sdk.md`，可运行示例在 `examples/plugins/`。

## 排序

搜索使用 fzf 匹配，加上来源权重、最多 20 次的使用计数和最近 7 天的活跃加成。使用记录保存在 SQLite 中。Open With 选择器共用应用使用记录，带 `Track` 的动作会在当前列表原地重排。

## 剪贴板和 daemon

`termcast daemon` 监听 macOS 剪贴板的文本和图片，同时维护应用索引和汇率缓存。安装 LaunchAgent：

```sh
termcast daemon install
```

socket 路径是 `$TMPDIR/termcast.sock`。

## Doctor 和收藏

运行 `termcast doctor` 检查配置、SQLite 存储、daemon、LaunchAgent、必需的 macOS 命令和终端环境。健康时退出码为 0。

在动作面板（`Ctrl+K`）中用 **Pin to top** 置顶结果。置顶项显示 `★` 并排在最前；动作面板内输入文字可以过滤动作。

## 浏览器终端

```sh
termcast web
termcast web --no-open
```

`termcast web` 在 `127.0.0.1` 上监听随机端口并生成随机 token，在浏览器打开页面，并通过登录 shell 配置启动 termcast（`$SHELL -l -i -c`）。页面、xterm.js、fit addon 和 image addon 都内置在二进制中。在宿主终端按 `Ctrl+C` 可提前结束。应用图标和剪贴板图片通过 iTerm2 inline image 协议渲染，xterm.js 使用 1.0 行高让边框字符连接。

## 配置

配置文件是 `~/.config/termcast/config.toml`。片段放在 `~/.config/termcast/snippets/*.toml`。脚本命令从 `[scripts] dirs` 扫描，并读取开头的 `# @termcast.*` 注释元数据。插件清单从 `[plugins] dirs`（默认 `~/.config/termcast/plugins`）加载，遵循 `docs/plugin-sdk.md` 中的 Plugin SDK v1 协议。
