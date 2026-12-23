---
title: FloatingWindow
designStatus: reviewed
internal: true
usedBy:
  - Menu
  - ContextMenu
  - Select
  - Combobox
  - Tooltip
  - HoverCard
  - Popover
  - DatePicker
description: 每个浮层从控件位置打开时用的那个窗口。
props:
  - name: kind
    type: "'list' | 'panel'"
    required: true
    description: '`list` 是控件层的列表：圆角 0、meta 字体、自带滚动视口。`panel` 是其他所有浮层：控件圆角、正文字体、0.5em 上下内边距、1em 左右内边距。'
slots:
  - name: default
    description: 窗口内容，通常是列表视口或面板正文。
---

FloatingWindow 是浮层从控件位置打开时用的那个表面。它负责细线环、背景、层级和字体，不负责位置：渲染它的 popper 通过属性提供位置、朝向和展开状态。

## 用法

把它放在设了 `as-child` 的 popper content 里，popper 元素本身就成了这个窗口。尺寸和滚动由调用方加 class 决定。面板上下内边距是 `0.5em`，左右是 `1em`。要给角落控件让位时，设 `--ui-panel-inline-end`。

```vue
<script setup lang="ts">
import { FloatingWindow } from '@froq/ui'
</script>

<template>
  <div class="ui">
    <FloatingWindow kind="panel"> 属于打开它的那个控件的内容。 </FloatingWindow>
  </div>
</template>
```

## 外观

`list` 是控件层的列表。圆角 0，1px `--ui-line` 细线环，无阴影，块方向内边距 4px，`12px/1.4` `--ui-font-meta`，最小宽度 9.5rem，自带滚动视口且不超过视口高度。Menu、ContextMenu、Select、Combobox 的列表都用它。

`panel` 是其他所有浮层。保留 `--ui-radius`、`14px/1.5` `--ui-font-text`，上下 `0.5em`、左右 `1em`。宽度和滚动留给组件。Tooltip、HoverCard、Popover 用这档内边距。Popover 把 `--ui-panel-inline-end` 加大，给关闭叉让位。DatePicker 保留同一层壳，自己用 `0.75em` 的均匀内距，因为内容是日历格子。

两档都只读这些 token。窗口自带 `ui` 类，因为 portal 出去的窗口必须自带 token 作用域。
