<script setup lang="ts">
import type { DateRangeValue } from '../../vue'
import { ref } from 'vue'
import DateRangePicker from './DateRangePicker.vue'

const range = ref<DateRangeValue>({ start: '', end: '' })
</script>

<template>
  <DateRangePicker
    v-model="range"
    label="Example range"
    locale="en-US"
    initial-date="2026-09-01"
    placeholder="Choose a range"
    prev-label="Previous month"
    next-label="Next month"
    clear-label="Clear range"
    today="2026-09-16"
    style="width: min(100%, 320px)"
  />
</template>
