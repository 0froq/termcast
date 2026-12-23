---
title: Card
designStatus: reviewed
description: 带强边框、大圆角，以及可选头部和页脚区域的面板。
slots:
  - name: header
    description: 可选头部内容。
  - name: default
    description: 卡片主体内容。
  - name: footer
    description: 可选页脚内容。
---

Card 是带有 header、body 和 footer 插槽的 `<div>` 面板。它没有 props 或 model。根节点不是 `<article>`，也不决定业务卡片的含义或布局；标题、操作和内容由消费端提供。面板停在页面上：底色 `--ui-bg`，边框 `--ui-line-strong`，圆角 `--ui-radius-lg`，底边下有 2px 的厚度。悬停时整张面板连同底边一起上移 2px，厚度仍是 2px。减少动效时不位移。header、body 和 footer 之间不画分隔线。

## 用法

```vue
<script setup lang="ts">
import { Badge, Button, Card } from '@froq/ui'
import '@froq/ui/tokens.css'
</script>

<template>
  <div class="ui">
    <Card>
      <template #header>
        <Badge>随手记录</Badge>
      </template>
      <h2>观察</h2>
      <p>收集日常的小观察。</p>
      <template #footer>
        <Button type="button"> 阅读记录 </Button>
      </template>
    </Card>
  </div>
</template>
```
