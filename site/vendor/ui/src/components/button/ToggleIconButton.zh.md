---
title: ToggleIconButton
designStatus: stable
description: 纯图标的按下状态按钮，按状态切换图案。
props:
  - name: label
    type: string
    required: true
    description: 无障碍名称。内容只有图标，必填。
  - name: type
    type: "'button' | 'submit' | 'reset'"
    default: button
    description: 原生按钮类型。
  - name: flavor
    type: "'framed' | 'bare'"
    default: framed
    description: `framed` 画细线框，`bare` 不要框，让图标自己承担可点的意思。
  - name: disabled
    type: boolean
    default: 'false'
    description: 禁用状态。
model:
  name: default
  type: boolean
  default: 'false'
  description: 按钮是否处于按下状态。激活时翻转，并同步 `aria-pressed`。
slots:
  - name: icon
    description: 关态图标，通常是 outline 或 linear 版本。
  - name: iconOn
    description: 开态图标，通常是实心版本。缺省回退到 `icon`。
---

ToggleIconButton 是 `ToggleButton` 的纯图标版：保持的状态，不是一次性动作。`label` 必填作为无障碍名称。`flavor` 决定表面：`framed` 穿和 `Button` 一样的细线框，`bare` 去掉框，交给图标自己表达可点。未按下时悬停铺一层 `--ui-wash`（带框的细线同时升到 `--ui-muted`）；按下保持 tone 淡底。按下时图标换成 tone 色；带框按钮另外填一层 10% 的 tone 淡底，裸按钮只有图标变色。

尺寸全部用 em：框是 `2.5em`，图标是 `1.25em`，所以在按钮上设 `font-size` 会让两者一起缩放。只想单独改图标就设 `--ui-toggle-icon-button-glyph-size`。

给同一个图形传不同形态——`icon` 用 outline、`iconOn` 用实心——状态变化就会表现为图标"填满"而不是布局跳动。文字版用 `ToggleButton`；一次性图标动作用 `IconButton`。

## 用法

```vue
<script setup lang="ts">
import { ToggleIconButton } from '@froq/ui'
import { ref } from 'vue'

const starred = ref(false)
</script>

<template>
  <div class="ui">
    <ToggleIconButton
      v-model="starred"
      label="收藏"
    >
      <template #icon>
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
        >
          <path d="m12 3 2.7 5.6 6.1.8-4.5 4.2 1.1 6-5.4-2.9-5.4 2.9 1.1-6L3.2 9.4l6.1-.8L12 3Z" />
        </svg>
      </template>
      <template #iconOn>
        <svg
          viewBox="0 0 24 24"
          fill="currentColor"
        >
          <path d="m12 3 2.7 5.6 6.1.8-4.5 4.2 1.1 6-5.4-2.9-5.4 2.9 1.1-6L3.2 9.4l6.1-.8L12 3Z" />
        </svg>
      </template>
    </ToggleIconButton>
  </div>
</template>
```
