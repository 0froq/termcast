---
title: 使用
description: 安装 termcast，了解快捷键、Shell 集成和前缀视图。
order: 1
---

## 安装

需要 Go 1.26 或更新版本、Xcode 命令行工具以及 cgo 来编译 macOS 桥接层：

```sh
go install github.com/0froq/termcast/cmd/termcast@latest
```

从源码构建并本地安装：

```sh
make install
scripts/install.sh --help
```

`make install` 会调用 `scripts/install.sh`，从当前 checkout 构建，并默认把 `termcast` 安装到 `~/.local/bin`。可用 `--prefix DIR` 或 `--bin-dir DIR` 指定其他位置。默认随后执行 `<安装目录>/termcast shell install` 安装当前 shell（zsh、bash 或 fish）的集成，传入 `--no-shell` 可跳过。再次运行脚本即可更新，也可以运行 `termcast update` 通过 `go install` 重新构建并安装最新版本（需要 Go 1.26+ 和 Xcode 命令行工具）。`scripts/install.sh --uninstall`（或 `make uninstall`）会移除二进制和受管理的 Shell 集成，不改动配置和数据文件。

其他源码目标：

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

`--cwd` 会设置内置 oo 解析器和 Shell 使用的目录，同时让上下文排序获得当前工作目录和仓库名。

## oo 参数

[oo](https://github.com/trimwork/oo) 是一个小型终端 opener，可以把 `:3000`、`owner/repo#225`、`src/app.ts:42` 这类简写解析成 URL、文件或命令。termcast 内置了 oo 解析器，所以在根搜索中直接输入 oo 参数就会显示解析后的目标，按 `Enter` 打开。

内置规则支持 `:3000`、`example.com`、`#225`、`owner/repo#225`、`owner/repo`、`pr`、`branch`、`commit`、`repo`、`src/app.ts:42` 以及已存在的文件和目录。冒号后跟非数字名称时，例如 `:my-repo`、`:owner/my-repo`、`:my-worktree`、`:my-repo@my-worktree` 或 `:my-repo@main`，会通过 `lo --json` 查找对应的 localhost 开发服务器。`@` 后面同时匹配 worktree 名或 branch 名。解析器读取同一份 `~/.config/oo/config.toml` 规则（也支持 `OO_CONFIG` 和 `XDG_CONFIG_HOME`），不需要安装 `oo` 命令。在 `[integrations]` 中设置 `oo = ""` 可以关闭解析器。自定义命令规则会在启动器中先确认再执行。如果只需要终端里的 opener，可以单独使用 oo。

## 快捷键

| 按键                                      | 行为                     |
| ----------------------------------------- | ------------------------ |
| `↑` / `↓`、`Ctrl+P` / `Ctrl+N` / `Ctrl+J` | 移动选择                 |
| `Enter`                                   | 执行当前动作             |
| `Ctrl+K`                                  | 打开动作面板             |
| `Esc`                                     | 返回根视图；在根视图退出 |
| `Ctrl+C`                                  | 退出                     |

在列表视图中，点击选中一行，双击执行，鼠标滚轮移动选择。

## Shell 集成（zsh、bash、fish）

安装二进制后运行：

```sh
termcast shell install
termcast shell status
termcast shell uninstall
```

`termcast shell install` 会检测 `$SHELL`，为对应 shell 写入托管片段，并在启动文件中加入 `# >>> termcast shell integration >>>` 块：zsh 使用 `~/.config/termcast/shell.zsh` 并从 `~/.zshrc` 加载；bash 使用 `~/.config/termcast/shell.bash` 并从 `~/.bashrc` 加载（readline 空格钩子需要 Bash 4+，macOS 自带的 Bash 3.2 不支持 `READLINE_LINE`）；fish 使用 `~/.config/termcast/shell.fish` 并从 `~/.config/fish/config.fish` 加载。新开 shell 后，输入 `termcast `（带尾随空格）会立刻打开 `termcast --inline`。内联模式把输入显示为一行普通命令行文字，不带边框输入框；保持 16 行面板（终端更矮时取终端高度），提示符靠近底部时会把提示符向上抬升以留出面板空间。退出时清空面板区域。也可以直接运行 `termcast --inline`，不切换到备用屏幕。集成启用后要运行 termcast 的子命令，请在前面加 `command`，例如 `command termcast shell uninstall`。`termcast shell install` 支持 zsh、bash 和 fish。目前只有 zsh 的空格触发在真实 shell 上实测过；bash 和 fish 片段已提供但未实机测试（Bash 需要 4+）。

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
| `> `      | 常驻 Shell   |
| `pin `    | 固定条目     |

前缀可以在 `[prefixes]` 中配置，匹配不区分大小写。所有前缀都必须带空格，所以 `clippy` 不会误触发视图。Shell 前缀默认为 `>`；在 `[prefixes]` 中设置 `shell = " "` 可改为单空格触发。在启动器中输入 `> ` 会打开位于禁用输入框和方角 termcast 外框下方的常驻 Shell 会话：它通过 PTY 以登录交互模式运行你本机的 `$SHELL`，因此启动配置、alias、函数、提示符、当前目录、环境变量、历史和交互式程序都与外面的终端一致。在空闲的 Shell 提示符下按 `Esc` 回到 termcast；如果前台有命令在运行，`Esc` 会发给该命令，等它退出后才会回到外层。按 `Ctrl+]` 始终可以回到 termcast 而不关闭 Shell；再次输入 `> ` 会回到同一个会话。`PgUp`/`PgDn` 或鼠标滚轮可翻阅历史；鼠标点击、拖动和滚轮会转发给启用了鼠标报告的前台程序，未启用鼠标报告的 alternate-screen 程序会把滚轮作为 Up/Down 键接收。Shell 程序也可以在外层终端支持图片渲染时显示 Kitty 和 Sixel 内联图片。输入 `exit` 关闭 Shell 并回到启动器。离开终端时，空闲 Shell 会重置回启动器；如果前台程序仍在运行，则保留 Shell 视图。输入 `pin ` 会显示完整的启动器列表，按 `Enter` 固定或取消固定选中的条目。每个前缀视图也会作为 `VIEW` 结果显示在根列表中，回车即可打开该视图。启用的插件也可以声明自己的前缀视图，例如 demo 清单中的 `demo `。

## 动作模式

在任意列表中完整匹配某个条目后输入 `.` 可打开它的 actions。解析时会忽略条目名称和查询里的空格，触发后匹配到的条目前缀会以保留正确大小写并带 `.` 的名称徽标高亮显示。列表显示小写的 action ID，空格和标点会被去掉。继续输入可过滤 actions，按 `Enter` 运行选中的 action。例如 `grokbot.` 打开 Grok Bot 的 actions，`grokbot.quit` 退出它。在 action 查询为空时按退格会回到普通列表，按 `Esc` 回到启动器。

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

搜索使用 fzf 匹配，加上来源权重、最多 20 次的使用计数和最近 7 天的活跃加成。使用记录保存在 SQLite 中。Open With 选择器共用应用别名、上下文和使用记录，带 `Track` 的动作会在当前列表原地重排。

在 `[aliases]` 中配置搜索别名。应用可以用稳定的 `bundle:<CFBundleIdentifier>`，其他候选用精确 key，例如 `app:<path>`、`script:<path>`、`snippet:<path>`、`file:<path>`、`sys:<id>`、`clip:<id>` 或 `lo:<pid>:<port>`：

```toml
[aliases]
"bundle:com.mitchellh.ghostty" = ["terminal", "term"]
"script:/Users/me/.config/termcast/scripts/deploy" = ["ship"]
```

别名参与模糊匹配，短查询也能命中，但不会改变显示的标题。命中别名会加上 `alias_boost`（默认 10），预览中会列出生效的别名。原有 `[emoji.aliases]` 和 `[prefixes]` 保持不变。

上下文排序使用有效工作目录和所在 git 仓库的名称（worktree 取主仓库名）。应用、脚本、片段、文件、`lo` 服务和 `oo` 结果如果在 key、标题、搜索文本、别名或 bundle id 中按词边界包含上下文名称，就会额外获得 `context_boost`（默认 10），空查询和非空查询都生效。预览会显示 `Context boost: +10 (matches "name")`。在 `[ranking]` 中设置 `context = false` 或 `context_boost = 0` 可以关闭。该加成是叠加的，fzf 匹配质量、来源权重、使用次数和最近活跃仍照常参与排序，置顶收藏仍然优先。

## 剪贴板和 daemon

`termcast daemon` 监听 macOS 剪贴板的文本和图片，同时维护应用索引和汇率缓存。安装 LaunchAgent：

```sh
termcast daemon install
```

socket 路径是 `$TMPDIR/termcast.sock`。

## Doctor 和收藏

运行 `termcast doctor` 检查配置、SQLite 存储、daemon、LaunchAgent、必需的 macOS 命令和终端环境。健康时退出码为 0。

在动作面板（`Ctrl+K`）中用 **Pin to top** 置顶结果，或输入 `pin ` 打开完整的启动器列表，按 `Enter` 固定或取消固定选中的条目。置顶项显示 `★`，在没有输入时排在最前，搜索时也优先；动作面板内输入文字可以过滤动作。

## 配置

配置文件是 `~/.config/termcast/config.toml`。片段放在 `~/.config/termcast/snippets/*.toml`。脚本命令从 `[scripts] dirs` 扫描，并读取开头的 `# @termcast.*` 注释元数据。插件清单从 `[plugins] dirs`（默认 `~/.config/termcast/plugins`）加载，遵循 `docs/plugin-sdk.md` 中的 Plugin SDK v1 协议。

搜索别名使用 `[aliases]`，key 可以是 `bundle:<bundle id>` 或精确候选 key；`[ranking]` 控制 `context`、`context_boost` 和 `alias_boost`（默认 `true`、`10`、`10`）。

## 脚本命令示例

`[scripts] dirs`（默认 `~/.config/termcast/scripts`）中的可执行脚本通过开头的 `# @termcast.*` 注释提供元数据，支持 `silent`、`inline` 和 `fullOutput` 模式。仓库的 `examples/scripts/` 提供可直接使用的示例：`git-branch.sh` 复制当前分支或 detached commit，`timestamp.sh` 接受可选的 `strftime` 格式并输出当前时间。把它们复制到脚本目录，或把 checkout 的 `examples/scripts` 路径加入 `[scripts] dirs`，并保持可执行权限。
