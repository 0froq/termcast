---
title: DateRangePicker
designStatus: reviewed
description: 打开范围日历的日期字段。
model:
  type: DateRangeValue
  default: "{ start: '', end: '' }"
  description: 开始和结束日期，格式为 `YYYY-MM-DD`。空字符串表示这一端尚未选择。
props:
  - name: label
    type: string
    required: true
    description: 可见标签，也是日历的名称。
  - name: locale
    type: string
    required: true
    description: 用来格式化范围和日历标签的 Intl locale。
  - name: initialDate
    type: string
    required: true
    description: 尚未选择开始日期时，用来确定初始月份的非空日期。
  - name: placeholder
    type: string
    required: true
    description: 尚未选择范围时显示的文字。
  - name: prevLabel
    type: string
    required: true
    description: 上个月按钮的无障碍名称。
  - name: nextLabel
    type: string
    required: true
    description: 下个月按钮的无障碍名称。
  - name: clearLabel
    type: string
    required: true
    description: 清除按钮的无障碍名称。
  - name: min
    type: string
    description: 可选的最早日期。
  - name: max
    type: string
    description: 可选的最晚日期。
  - name: today
    type: string
    description: 调用方提供的今日标记。
  - name: isDateDisabled
    type: '(date: string) => boolean'
    description: 禁用某个日期的回调。
  - name: disabled
    type: boolean
    default: 'false'
    description: 禁用触发器和清除。
  - name: readonly
    type: boolean
    default: 'false'
    description: 可以浏览，但不能改范围。
  - name: weekStartsOn
    type: '0 | 1 | 2 | 3 | 4 | 5 | 6'
    description: 一周的第一天。
  - name: dir
    type: "'ltr' | 'rtl'"
    description: 阅读方向。
  - name: name
    type: string
    description: 开始日期的隐藏输入名称。
  - name: endName
    type: string
    description: 结束日期的隐藏输入名称。
  - name: form
    type: string
    description: 隐藏输入所属的表单 id。
  - name: portalTo
    type: string | HTMLElement
    description: 传送目标。
slots:
  - name: day
    description: 接收 date、day、selected、disabled、today、start 和 end。
---

DateRangePicker 和 DatePicker 用同一条字段线。面板是 RangeCalendar。字段显示格式化后的开始和结束。只选了开始、还没选结束时，字段显示开始日期和一个短横。

两端都选好之前，弹出层保持打开。选好结束日期后关闭。清除按钮把两端都设成空字符串。`v-model:open` 是单独的布尔值，默认 `false`。

没有原生形态。平台没有日期范围输入。`name` 提交开始日期，`endName` 提交结束日期。

## 用法

```vue
<script setup lang="ts">
import type { DateRangeValue } from '@froq/ui/vue'
import { DateRangePicker } from '@froq/ui'
import { ref } from 'vue'
import '@froq/ui/tokens.css'

const stay = ref<DateRangeValue>({ start: '', end: '' })
</script>

<template>
  <div class="ui">
    <DateRangePicker
      v-model="stay"
      label="入住"
      locale="zh-CN"
      initial-date="2026-09-01"
      placeholder="选择范围"
      prev-label="上个月"
      next-label="下个月"
      clear-label="清除范围"
    />
  </div>
</template>
```
