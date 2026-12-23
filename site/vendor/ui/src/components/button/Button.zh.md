---
title: Button
designStatus: stable
description: 采用统一轻量表面样式的原生按钮。
props:
  - name: type
    type: "'button' | 'submit' | 'reset'"
    default: button
    description: 原生按钮类型。默认 `button`，点击时不会意外提交外层表单。
  - name: action
    type: '() => unknown | Promise<unknown>'
    description: 点击时执行的动作。resolve 闪成功，reject 闪失败。
slots:
  - name: default
    description: 按钮内容。
---

Button 渲染为原生 `<button>`。使用默认插槽放置按钮文字或内容。组件没有显式声明 `disabled` 属性，但 Vue 会自动将 `disabled`、`name`、`aria-label`、`class`、`style` 等未声明属性透传到根 button。组件里的样式都是普通 scoped 类，所以你传的 `style` 不用 `!important` 就能覆盖。

尺寸跟着字号走。内距是 `0.25em 0.75em`，角标是 `0.25em`，所以放进大字号排版里也不会显得挤。两者都在 0.25em 网格上。静止时描边用 `--ui-line`，hover 用 `--ui-muted`，focus 用 `--ui-fg`，圆角用 `--ui-radius`。悬停时按钮下面还会铺一层 `--ui-wash`。

## 用法

```vue
<script setup lang="ts">
import { Button } from '@froq/ui'
</script>

<template>
  <div class="ui">
    <Button type="button"> 保存 </Button>
  </div>
</template>
```
