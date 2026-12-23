---
title: MenuItems
designStatus: reviewed
internal: true
usedBy:
  - Menu
  - ContextMenu
description: 菜单窗口里的行列表。
props:
  - name: items
    type: MenuItem[]
    required: true
    description: 行数据，包含 value、label，以及可选的 disabled、separatorBefore 和 children。
  - name: kind
    type: "'dropdown' | 'context'"
    default: dropdown
    description: 使用哪一套 Reka 行原语。Menu 传 dropdown，ContextMenu 传 context。
  - name: portalTo
    type: string | HTMLElement
    description: 子菜单窗口传送到的位置。不传时子菜单留在原地。
slots:
  - name: item
    description: 行内容，参数为 { item }。label 仍是纯文本，用于键盘搜索。
---

MenuItems 渲染菜单里的行：文字、分隔线、禁用行，以及会自己再开一层窗口的子菜单。它渲染的是 Reka 的行原语，所以必须落在菜单根和菜单窗口里面。Menu 和 ContextMenu 正好把它们组装起来，下面的 demo 就是一个围着这些行打开的真菜单。

## 外观

行在被指到之前是 `--ui-muted`，高亮时取 6% 的 `--ui-fg` 底色和 `--ui-fg` 文字，当前行在起始侧槽位放 3px `--ui-accent` 竖条。分隔线是 1px `--ui-line`，上下各 4px。带子项的行带 5px 转角箭头，RTL 下镜像，打开时再叠一层窗口。

这些都只读这些 token，行淡入和箭头过渡在 `prefers-reduced-motion: reduce` 下停下。
