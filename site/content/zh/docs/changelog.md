---
title: 更新日志
description: termcast 的主要改动。
order: 3
---

## 0.1.5

- 剪贴板历史现在保持时间顺序（置顶优先，然后最新在前）。使用次数和收藏加成不再重排列表，输入查询过滤时也保持该顺序。
- 在剪贴板条目上按 `Enter` 现在会把内容贴到上一个应用的输入框：termcast 先写入剪贴板，隐藏 Rex Quick Terminal，再发送 `Cmd+V`。`Copy` 仍保留在动作面板中，并继续关闭 Quick Terminal。
- 剪贴板 PNG 不再带上 macOS 重新编码时写入的错误 gamma 2.2 `gAMA` 块，从 `clip ` 复制回去的图片会保持原来的颜色。

## 0.1.4

- 新增内置 oo 参数支持。[oo](https://github.com/trimwork/oo) 是一个小型终端 opener，可以把 `:3000`、`owner/repo#225`、`src/app.ts:42` 这类简写解析成 URL、文件或命令。termcast 内嵌来自 `github.com/trimwork/oo` v0.1.0 的解析器，所以这些参数可以直接在根搜索中使用，不再需要安装 `oo` 命令。解析器读取 `~/.config/oo/config.toml`。命令规则会先确认再执行，在 `[integrations]` 中设置 `oo = ""` 可关闭解析器。
- 从 termcast 打开 Rex 时会先隐藏 Rex Quick Terminal，再拉起 Rex 主窗口，让主窗口保持焦点。

## 0.1.3

- 新增点号动作模式：完整匹配条目后输入 `.` 打开它的 actions，按 action ID 过滤并按 `Enter` 运行。匹配时忽略空格，条目名称会渲染为保留正确大小写并带 `.` 的前缀徽标。
- 列表视图和 Shell 模式加入鼠标操作：点击选中、双击运行、滚轮移动列表或翻阅 Shell 历史，并把鼠标事件转发给启用了鼠标报告的 Shell 程序。未启用鼠标报告的 alternate-screen 程序会把滚轮作为 Up/Down 键接收。
- 外层终端支持图片渲染时，Shell 现在可以显示 Kitty 和 Sixel 内联图片。
- 选中行的前景样式现在统一作用于标题、副标题、标签和运行指示。

## 0.1.2

- 常驻 Shell 改为显示在禁用输入框下方，默认用 `> ` 进入（设置 `shell = " "` 可改为单空格）。`Esc` 和 `Ctrl+]` 保留会话；焦点切换时空闲 Shell 会重置回启动器，前台程序仍在运行时保留 Shell 视图。
- 新增 `pin ` 前缀，显示完整启动器列表；按 `Enter` 固定或取消固定选中条目，清空 pin 查询并留在 pin 模式。置顶项显示 `★`，空查询和搜索时优先，并持久化到 SQLite。
- 系统应用扫描现在支持符号链接应用。

## 0.1.1

- termcast 在执行动作后保持常驻，打开条目后重置输入，打开条目时隐藏 Rex Quick Terminal，运行 Rex 时把 main 窗口拉到前台。
- 剪贴板 URL 条目会预览 Open Graph 图片，带加载提示和 10 分钟缓存。右侧预览的元数据字段对齐 key、冒号和 value，长内容换行保持悬挂缩进。
- 新增 `termcast update`，通过 `go install` 重新构建并安装最新版本。
- 站点：更新 OG 图和社交元数据，首屏 demo 加入 Shell 和 prefix 输入场景。

## 0.1.0

- termcast for macOS 首次公开发布。
- 启动器功能：应用、剪贴板历史、文件搜索、emoji、片段、Script Commands、插件、计算与换算、系统命令，以及可选的 `oo` 和 `lo` 集成。
- `> ` 常驻嵌入 Shell 模式，位于带标签的 termcast 外框内，通过 PTY 使用本机 `$SHELL` 的登录与交互配置。
- 搜索别名、上下文排序、收藏、动作面板过滤和基于应用使用记录的排序。
- 自适应配色、整行选中、方形输入框、内联图片，以及可配置的动作面板和退出键。
- 落地页 Quick Terminal 设置、zsh、bash 和 fish 的 Shell 集成、`termcast doctor`、本地安装脚本和 `make dist` 发布包。
- 已知限制：Shell 模式不支持鼠标滚轮或 Kitty/Sixel 内联图片，`Ctrl+Q` 是全局退出键，退出 termcast 会结束 Shell 会话。预编译压缩包未签名、未公证。Shell 集成只在 zsh 上实测过，bash（4+）和 fish 片段未实机测试。

## 0.0.1

- 早期启动器开发快照。
