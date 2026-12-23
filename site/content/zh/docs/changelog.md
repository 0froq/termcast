---
title: 更新日志
description: termcast 的主要改动。
order: 3
---

## 未发布

- 加入 MIT `LICENSE`，以及支持可选 zsh 集成和卸载的本地安装脚本 `scripts/install.sh`（`make install`）。
- 在 `examples/scripts/` 加入可直接使用的 Script Command 示例。
- 新增 `termcast doctor` 和带校验和的 `make dist` 发布包。
- 动作面板新增收藏/置顶、置顶排序和实时动作过滤。
- 新增 `termcast web`，使用内嵌 xterm.js 和登录 shell 配置的本地浏览器终端。通过 iTerm2 inline image 协议渲染应用图标和剪贴板图片，并使用 1.0 行高。
- 通过 Bubble Tea v2 图片管线加入应用图标预览并恢复剪贴板图片预览。
- 应用预览精简为 Bundle ID 和路径。
- 应用搜索隐藏隐藏安装目录和嵌套的 helper app bundle。
- Open With 选择器接入应用使用记录，并在当前会话中实时重排。

## 0.1.0

- 初始启动器：应用、计算与换算、系统命令、剪贴板历史、文件搜索、emoji、片段、脚本命令、oo 与 lo 集成。
- 加入自适应配色、整行选中、方形输入框和细竖线光标的 TUI。
- 加入 macOS daemon、LaunchAgent 管理、SQLite 存储、汇率缓存和 Quick Terminal 配方。
