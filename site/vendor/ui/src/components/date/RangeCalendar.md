---
title: RangeCalendar
designStatus: reviewed
description: A single-month Gregorian calendar that selects a start date and an end date.
model:
  type: DateRangeValue
  default: "{ start: '', end: '' }"
  description: Start and end in YYYY-MM-DD form. An empty string means that end is unset.
props:
  - name: label
    type: string
    required: true
    description: Accessible calendar name.
  - name: locale
    type: string
    required: true
    description: Intl locale used for month, weekday, and day labels.
  - name: initialDate
    type: string
    required: true
    description: Non-empty YYYY-MM-DD date used for the initial visible month when no start is selected.
  - name: prevLabel
    type: string
    required: true
    description: Accessible name for the previous-month button.
  - name: nextLabel
    type: string
    required: true
    description: Accessible name for the next-month button.
  - name: min
    type: string
    description: Inclusive minimum selectable date in YYYY-MM-DD form.
  - name: max
    type: string
    description: Inclusive maximum selectable date in YYYY-MM-DD form.
  - name: today
    type: string
    description: Optional caller-supplied YYYY-MM-DD marker.
  - name: isDateDisabled
    type: '(date: string) => boolean'
    description: Callback that disables a Gregorian date string.
  - name: disabled
    type: boolean
    default: 'false'
    description: Disable date selection and calendar navigation.
  - name: readonly
    type: boolean
    default: 'false'
    description: Allow navigation but prevent changing the range.
  - name: weekStartsOn
    type: '0 | 1 | 2 | 3 | 4 | 5 | 6'
    description: First weekday, from Sunday (0) through Saturday (6).
  - name: dir
    type: "'ltr' | 'rtl'"
    description: Reading and keyboard direction.
  - name: initialFocus
    type: boolean
    default: 'false'
    description: Focus the calendar after mount.
events:
  - name: viewChange
    payload: string
    description: Date anchoring the visible month after it changes.
  - name: select
    payload: DateRangeValue
    description: Emitted when the user changes the range, including a start with an empty end.
slots:
  - name: day
    description: Receives date, day, selected, disabled, today, start, and end.
---

RangeCalendar uses the same month grid as Calendar. The first chosen day is the start. The second chosen day is the end. If the second day is earlier, the two ends swap. Until the end is chosen, `end` stays `''`.

The start and end days use the same filled circle as a selected Calendar day. Days between them share one `--ui-wash` band on each row. The band stops at the row edge. While the end is still being chosen, the days under the pointer preview that span.

The model is `{ start, end }`. Dates are Gregorian `YYYY-MM-DD` strings and are not converted through the local time zone. `DateRangeValue` is exported from `@froq/ui` and `@froq/ui/vue`.

## Usage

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
      label="Choose a range"
      locale="en-US"
      initial-date="2026-09-01"
      prev-label="Previous month"
      next-label="Next month"
    />
  </div>
</template>
```
