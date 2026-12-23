<script setup lang="ts">
import type { DateRangeValue } from '../../vue'
import { ref } from 'vue'
import RangeCalendar from './RangeCalendar.vue'

const range = ref<DateRangeValue>({ start: '2026-09-08', end: '2026-09-15' })
</script>

<template>
  <RangeCalendar
    v-model="range"
    label="Example range"
    locale="en-US"
    initial-date="2026-09-01"
    today="2026-09-01"
    min="2026-09-01"
    max="2026-12-31"
    prev-label="Previous month"
    next-label="Next month"
  />
</template>
