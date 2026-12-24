---
title: 更新日志
description: termcast 的主要改动。
order: 3
---

## 未发布

- Shell 模式的已知限制：嵌入终端不支持鼠标滚轮（用 `PgUp`/`PgDn`），不转发 Shell 工具里的 Kitty/Sixel 内联图片，`Ctrl+Q` 是全局退出键，退出 termcast 会结束 Shell 会话。
- 修复系统或终端切换浅色/深色主题后，TUI 调色板没有完整重绘的问题。
- 发布说明：预编译压缩包未签名、未公证（没有 Apple Developer 账号）；建议用 `go install`、`make install` 或源码构建。Shell 集成只在 zsh 上实测过，bash（4+）和 fish 片段未实机测试。

- 加入 MIT `LICENSE`，以及支持可选 zsh 集成和卸载的本地安装脚本 `scripts/install.sh`（`make install`）。
- 在 `examples/scripts/` 加入可直接使用的 Script Command 示例。
- 新增 `termcast doctor` 和带校验和的 `make dist` 发布包。
- 动作面板新增收藏/置顶、置顶排序和实时动作过滤。
- 新增位于方角 termcast 外框内的 `> ` 常驻嵌入 Shell 模式，通过 PTY 使用本机 `$SHELL` 的登录与交互配置；Shell 提示符空闲时按 `Esc` 回到 termcast，前台命令运行时 `Esc` 发给该命令，`Ctrl+]` 始终可回到 termcast 而不关闭会话。新增可配置的 `keys.quit`（默认 `Ctrl+Q`）用于退出 termcast 而不是 `Esc`。
- 通过 Bubble Tea v2 图片管线加入应用图标预览并恢复剪贴板图片预览。
- 应用预览精简为 Bundle ID 和路径。
- 应用搜索隐藏隐藏安装目录和嵌套的 helper app bundle。
- Open With 选择器接入应用使用记录，并在当前会话中实时重排。
- 新增 zsh、bash 和 fish 的空格触发 Shell 集成（`termcast shell install`）；bash 的 readline 钩子需要 Bash 4+。
- 移除 snippet 的 `{cursor}` 占位符，并把 Quick Terminal 设置简化到落地页。

## 0.1.0

- 初始启动器：应用、计算与换算、系统命令、剪贴板历史、文件搜索、emoji、片段、脚本命令、oo 与 lo 集成。
- 加入自适应配色、整行选中、方形输入框和细竖线光标的 TUI。
- 加入 macOS daemon、LaunchAgent 管理、SQLite 存储、汇率缓存和 Quick Terminal 配方。
