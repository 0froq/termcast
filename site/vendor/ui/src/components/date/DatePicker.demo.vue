<script setup lang="ts">
import { ref } from 'vue'
import DatePicker from './DatePicker.vue'

const picked = ref('')
const typed = ref('2026-09-30')
</script>

<template>
  <DatePicker
    v-model="picked"
    label="Example date"
    locale="en-US"
    initial-date="2026-09-01"
    placeholder="Choose a date"
    prev-label="Previous month"
    next-label="Next month"
    clear-label="Clear date"
    close-label="Close calendar"
    today="2026-09-16"
    style="width: min(100%, 320px)"
  />
  <DatePicker
    v-model="typed"
    native
    label="Native date"
    locale="en-US"
    initial-date="2026-09-30"
    placeholder="Choose a date"
    prev-label="Previous month"
    next-label="Next month"
    clear-label="Clear date"
    close-label="Close calendar"
    min="2026-01-01"
    max="2026-12-31"
    name="native-date"
    style="width: min(100%, 320px)"
  />
</template>
