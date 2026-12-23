<script setup lang="ts">
import type { ChoiceOption } from '../../vue'
import { ref } from 'vue'
import Select from './Select.vue'

const options: ChoiceOption[] = [
  { value: 'quiet', label: 'Quiet' },
  { value: 'plain', label: 'Plain' },
  { value: 'loud', label: 'Loud' },
]

const tone = ref('plain')
const accents = [
  '#62b66c',
  'rgb(54 130 224)',
  'hsl(285 55% 50%)',
  'oklch(65% 0.16 45)',
  'color(display-p3 0.2 0.65 0.4)',
  'var(--ui-fg)',
]
</script>

<template>
  <!-- The two presentations sit side by side so a reviewer can see they paint the
       same surface: only the dropdown itself differs. -->
  <div class="demo-grid">
    <Select
      v-model="tone"
      label="Custom"
      :options="options"
    />
    <Select
      v-model="tone"
      label="Native"
      :options="options"
      native
    />
    <Select
      v-model="tone"
      label="Custom framed"
      :options="options"
      framed
    />
    <Select
      v-model="tone"
      label="Native framed"
      :options="options"
      framed
      native
    />
    <Select
      v-model="tone"
      label="Custom disabled"
      :options="options"
      disabled
    />
    <Select
      v-model="tone"
      label="Native disabled"
      :options="options"
      disabled
      native
    />
  </div>
  <p class="demo-readout">
    {{ tone }}
  </p>
  <div class="demo-grid">
    <Select
      v-for="accent in accents"
      :key="accent"
      v-model="tone"
      :label="accent"
      :options="options"
      :accent="accent"
    />
  </div>
</template>

<style scoped>
.demo-grid {
  display: grid;
  gap: 16px 24px;
  grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
}

.demo-grid + .demo-grid {
  margin-block-start: 24px;
}
</style>
