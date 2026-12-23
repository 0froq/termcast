---
title: RangeCalendar
designStatus: reviewed
description: 选择开始日期和结束日期的单月 Gregorian 日历。
model:
  type: DateRangeValue
  default: "{ start: '', end: '' }"
  description: 开始和结束日期，格式为 `YYYY-MM-DD`。空字符串表示这一端尚未选择。
props:
  - name: label
    type: string
    required: true
    description: 日历的无障碍名称。
  - name: locale
    type: string
    required: true
    description: 用于月份、星期和日期标签的 Intl locale。
  - name: initialDate
    type: string
    required: true
    description: 尚未选择开始日期时，用来确定初始可见月份的非空日期。
  - name: prevLabel
    type: string
    required: true
    description: 上个月按钮的无障碍名称。
  - name: nextLabel
    type: string
    required: true
    description: 下个月按钮的无障碍名称。
  - name: min
    type: string
    description: 可选的最早日期，含当天。
  - name: max
    type: string
    description: 可选的最晚日期，含当天。
  - name: today
    type: string
    description: 调用方提供的今日标记。
  - name: isDateDisabled
    type: '(date: string) => boolean'
    description: 禁用某个日期的回调。
  - name: disabled
    type: boolean
    default: 'false'
    description: 禁用选择和翻月。
  - name: readonly
    type: boolean
    default: 'false'
    description: 可以翻月，但不能改范围。
  - name: weekStartsOn
    type: '0 | 1 | 2 | 3 | 4 | 5 | 6'
    description: 一周的第一天，0 是星期日。
  - name: dir
    type: "'ltr' | 'rtl'"
    description: 阅读和键盘方向。
  - name: initialFocus
    type: boolean
    default: 'false'
    description: 挂载后聚焦日历。
events:
  - name: viewChange
    payload: string
    description: 可见月份变化后的锚点日期。
  - name: select
    payload: DateRangeValue
    description: 用户改动范围时触发，包括只有开始、结束仍为空的时候。
slots:
  - name: day
    description: 接收 date、day、selected、disabled、today、start 和 end。
---

RangeCalendar 和 Calendar 用同一套月视图。先选的一天是开始，再选的一天是结束。如果第二天更早，两端对调。结束日期还没选时，`end` 是空字符串。

开始和结束用和 Calendar 选中日相同的实心圆。中间的日子在同一行里共用一条 `--ui-wash`。这条底色在行尾断开。结束日期还在选的时候，指针下的日子会预览这一段。

model 是 `{ start, end }`。日期是 Gregorian `YYYY-MM-DD`，不按本地时区换算。`DateRangeValue` 从 `@froq/ui` 和 `@froq/ui/vue` 导出。

## 用法

```vue
<script setup lang="ts">
import type { DateRangeValue } from '@froq/ui/vue'
import { RangeCalendar } from '@froq/ui'
import { ref } from 'vue'
import '@froq/ui/tokens.css'

const range = ref<DateRangeValue>({ start: '', end: '' })
</script>

<template>
  <div class="ui">
    <RangeCalendar
      v-model="range"
      label="选择范围"
      locale="zh-CN"
      initial-date="2026-09-01"
      prev-label="上个月"
      next-label="下个月"
    />
  </div>
</template>
```
