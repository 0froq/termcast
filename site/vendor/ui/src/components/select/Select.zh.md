---
title: Select
designStatus: reviewed
description: 自定义下拉框与原生 select 共用一套外观的单选控件。
model:
  type: string
  required: true
  description: 当前选项的值。
props:
  - name: native
    type: boolean
    default: 'false'
    description: 使用平台原生 select 代替自定义下拉框，两种模式外观一致。
  - name: hideLabel
    type: boolean
    default: 'false'
    description: 隐藏可见标签，仍保留无障碍名称。
  - name: accent
    type: string
    description: 可选 CSS 颜色，在本控件内覆盖 --ui-accent。
  - name: align
    type: start | center | end
    default: start
    description: 自定义下拉框相对触发按钮的对齐方式。
  - name: disabled
    type: boolean
    description: 禁用控件，两种模式均支持。
  - name: required
    type: boolean
    description: 表单提交时要求有值。
  - name: name
    type: string
    description: 表单字段名，两种模式均支持。
  - name: framed
    type: boolean
    default: 'false'
    description: 用完整描边代替下划线。
  - name: label
    type: string
    required: true
    description: 下拉框上显示的文字标签。
  - name: options
    type: ChoiceOption[]
    required: true
    description: 包含字符串 value、label 和可选 disabled 的选项数组。
---

Select 默认渲染自定义的 combobox/listbox。需要平台原生行为时设置 `native`，控件外观不变。选项格式为 `{ value, label, disabled? }`，通过 `v-model` 绑定字符串。两种模式都支持 `disabled`、`required`、`name`。其他属性和事件透传给原生 select 或自定义触发按钮；`class`、`style` 放在外层容器。仅支持单选，请用 `v-model`，不支持额外的 `value` 或 `multiple`。

## 用法

```vue
<script setup lang="ts">
import { Select } from '@froq/ui'
import { ref } from 'vue'

const options = [
  { value: 'quiet', label: '安静' },
  { value: 'plain', label: '普通' },
]
const tone = ref('plain')
</script>

<template>
  <div class="ui">
    <Select
      v-model="tone"
      label="风格"
      :options="options"
    />
  </div>
</template>
```

## 外观

两种模式绘制同一个表面，使用安静控件的字号：`--ui-font-text`、14px，与 Pick 的文字同级。默认是细线下划线；设置 `framed` 时改为完整 `--ui-line` 描边，并采用 Combobox 的 2px 控件圆角。箭头沿用 Button 给浮层触发按钮的标记，距行末 12px，尾部 31px padding 为它留位；箭头忽略指针事件，鼠标、键盘、触摸和辅助技术交互仍由 select 处理。悬停时线抬到 45% 墨色，聚焦和自定义列表展开时变为 `--ui-accent`，禁用时文字为 `--ui-muted`。表面上不使用 token 之外的颜色。字段撑满容器，最宽 16rem。列表至少和字段一样宽，某行更长时再加宽，但不超过视口。

自定义列表与 Menu 相同：`--ui-line` 细线、圆角 0、无阴影、12px `--ui-font-meta`。高亮行为 `--ui-fg` 文字加 6% `--ui-fg` 底色。选中行保持 `--ui-fg` 文字，并在起始侧槽位放 3px `--ui-accent` 竖条。选中和禁用是独立状态。方向键、文字搜索、Enter/Space、Esc 及点击外部关闭由 Reka UI 处理。下拉内容即使通过 portal 渲染，也保留在控件的 token 作用域内。减少动态效果设置会禁用自定义列表的过渡。见[语言](/docs/language)。

```vue
<Select v-model="tone" :options="options" label="风格" hide-label accent="oklch(65% 0.16 145)" />
```

`accent` 直接写入 `--ui-accent`，接受浏览器支持的 HEX（含透明度）、命名颜色、`rgb()`、`hsl()`、`oklch()`、`color(display-p3 ...)` 和 `var(--brand-color)`。不做仅支持 HEX 的解析或 JavaScript 转换。不传时继承调用方的 accent。应选择与 `--ui-bg` 有足够对比度的颜色；组件不自动校正对比度或透明度。

`option` 插槽参数为 `{ option }`，可为选项文字补充 `lang` 等属性。原生模式渲染纯文本选项，忽略该插槽。`option.label` 保持纯文本，用于键盘搜索和当前值。标准样式无需触发按钮插槽。
