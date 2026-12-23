---
title: DialogFrame
designStatus: reviewed
internal: true
usedBy:
  - Dialog
  - Drawer
description: 模态框渲染进去的那个外壳。
props:
  - name: title
    type: string
    description: 外壳顶部的标题，用 display 字体。
  - name: description
    type: string
    description: 标题下方的灰色说明，为空时不渲染。
  - name: closeLabel
    type: string
    description: 关闭按钮的无障碍名称。渲染关闭按钮时必填。
  - name: renderClose
    type: boolean
    default: 'true'
    description: 是否在右上角画安静样式的关闭按钮。Drawer 自带把手时关掉。
slots:
  - name: default
    description: 正文，位于头部和页脚之间。
  - name: footer
    description: 细线上方的操作区。插槽为空时不渲染。
---

DialogFrame 是模态框渲染进去的那个外壳：1px `--ui-line-strong` 面板、2px 控件圆角、28px `--ui-font-display` 标题、灰色说明、右上角安静样式的关闭按钮、正文，以及细线上方的页脚。它固定在视口中央，并在自己的最大高度里滚动。

## 用法

通常你通过 Dialog 拿到这个外壳，模态根、遮罩、焦点处理和关闭行为都由它提供。

```vue
<script setup lang="ts">
import { Dialog } from '@froq/ui'
import { ref } from 'vue'

const open = ref(false)
</script>

<template>
  <div class="ui">
    <Dialog
      v-model="open"
      title="文档详情"
      close-label="关闭"
    >
      <p>正文由调用方提供。</p>
    </Dialog>
  </div>
</template>
```

只有自己提供模态根时才直接渲染这个外壳。它的标题、说明和关闭按钮是 Reka 的 dialog 原语，需要上方有那个根。

## 外观

面板、标题、说明、正文间距、页脚细线和关闭按钮只读这些 token。关闭按钮是库里统一的 14px 细线交叉，装在右上角 28px 的点击区里，距两条边各 14px。
