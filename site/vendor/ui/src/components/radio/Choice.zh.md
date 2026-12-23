---
title: Choice
designStatus: reviewed
description: 在一排词里选一个，用滑动的线或手绘的圈来标记。
model:
  type: T
  required: true
  description: 当前选中项的值。
props:
  - name: options
    type: 'ChoiceOption<T>[]'
    required: true
    description: 这些词。每项有 value 和 label，也可以设置为禁用。
  - name: label
    type: string
    description: 页面上可见、用于命名这一组的标签。
  - name: flavor
    type: "'rule' | 'circle'"
    default: rule
    description: 标记。`rule` 沿着词滑过一条线，`circle` 在词外画一个圈。
  - name: orientation
    type: "'horizontal' | 'vertical'"
    default: horizontal
    description: 词排成一行或一列。排成一列时，线移到词的起始侧。
  - name: color
    type: string
    description: 线和圈的颜色。任何 CSS 颜色。默认用 accent。
  - name: name
    type: string
    description: 用一个隐藏 input 提交选中的值。这不是原生 radio，不提供原生必填校验。
  - name: disabled
    type: boolean
    default: 'false'
    description: 禁用整组。
---

Choice 是在几个词里选一个，不是一叠方框。`flavor` 只改标记，两种标记用同一个颜色：默认 accent，`color` 可以改。`rule` 让选中的词留在前景，一条线滑到下一个词，先拉伸跨过空隙再收拢到新词上。排成一行时线在词下方，排成一列时线移到词的起始侧。`circle` 在词外画一个松的圈，每次改选再画一遍，旧圈同时沿着笔画退去。减少动效时不滑动也不重画。

自定义按钮单选组只有一个 Tab 停靠。方向键、Home 和 End 移动选择，并跳过禁用项；带修饰键时不会拦截按键。如果当前值不存在或已禁用，第一个可用项会成为 Tab 入口，但不会因此修改模型。所有选项都禁用时，组内没有 Tab 入口。`disabled` 属性会禁用整组。

`name` 会渲染一个隐藏 input 来提交选中的值。它不是原生 radio 组，所以不提供原生必填校验。表单需要真正的 radio input 时用 `RadioGroup`。

## 用法

```vue
<script setup lang="ts">
import { Choice } from '@froq/ui'
import { ref } from 'vue'

const tone = ref('plain')
const options = [
  { value: 'quiet', label: 'quiet' },
  { value: 'plain', label: 'plain' },
  { value: 'loud', label: 'loud' },
]
</script>

<template>
  <div class="ui">
    <Choice
      v-model="tone"
      label="Tone"
      :options="options"
    />
  </div>
</template>
```
