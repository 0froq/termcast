---
title: DateRangePicker
designStatus: reviewed
description: A date field that opens a range calendar.
model:
  type: DateRangeValue
  default: "{ start: '', end: '' }"
  description: Start and end in YYYY-MM-DD form. An empty string means that end is unset.
props:
  - name: label
    type: string
    required: true
    description: Visible field label and calendar name.
  - name: locale
    type: string
    required: true
    description: Intl locale used to format the range and calendar labels.
  - name: initialDate
    type: string
    required: true
    description: Non-empty YYYY-MM-DD date used for the initial calendar month when no start is selected.
  - name: placeholder
    type: string
    required: true
    description: Text shown when no range is selected.
  - name: prevLabel
    type: string
    required: true
    description: Accessible name for the previous-month button.
  - name: nextLabel
    type: string
    required: true
    description: Accessible name for the next-month button.
  - name: clearLabel
    type: string
    required: true
    description: Accessible name for the clear button.
  - name: min
    type: string
    description: Inclusive minimum selectable date.
  - name: max
    type: string
    description: Inclusive maximum selectable date.
  - name: today
    type: string
    description: Optional caller-supplied today marker.
  - name: isDateDisabled
    type: '(date: string) => boolean'
    description: Callback that disables a Gregorian date string.
  - name: disabled
    type: boolean
    default: 'false'
    description: Disable the trigger and clearing.
  - name: readonly
    type: boolean
    default: 'false'
    description: Allow browsing but prevent changing the range.
  - name: weekStartsOn
    type: '0 | 1 | 2 | 3 | 4 | 5 | 6'
    description: First weekday.
  - name: dir
    type: "'ltr' | 'rtl'"
    description: Reading direction.
  - name: name
    type: string
    description: Hidden input name for the start date.
  - name: endName
    type: string
    description: Hidden input name for the end date.
  - name: form
    type: string
    description: Optional form id for the hidden inputs.
  - name: portalTo
    type: string | HTMLElement
    description: Teleport target.
slots:
  - name: day
    description: Receives date, day, selected, disabled, today, start, and end.
---

DateRangePicker uses the same field line as DatePicker. The panel is a RangeCalendar. The field shows the formatted start and end. After the start is chosen and before the end is chosen, the field shows the start and a dash.

The popover stays open until both ends are chosen. Choosing the end closes it. The clear button sets both ends to `''`. `v-model:open` is a separate boolean and defaults to `false`.

There is no native flavor. The platform has no date-range input. `name` submits the start. `endName` submits the end.

## Usage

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
      label="Stay"
      locale="en-US"
      initial-date="2026-09-01"
      placeholder="Choose a range"
      prev-label="Previous month"
      next-label="Next month"
      clear-label="Clear range"
    />
  </div>
</template>
```
