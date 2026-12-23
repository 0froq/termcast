<script setup lang="ts">
import { ref } from 'vue'
import Choice from './Choice.vue'

type Tone = 'quiet' | 'plain' | 'loud'
type Weight = 'light' | 'regular' | 'bold'

const tone = ref<Tone>('plain')
const circled = ref<Tone>('plain')
const stacked = ref<Tone>('quiet')
const weight = ref<Weight>('light')
const circledWeight = ref<Weight>('light')
const stackedWeight = ref<Weight>('regular')
const locked = ref<Tone>('plain')
const tinted = ref<Tone>('loud')

const tones: { value: Tone; label: string }[] = [
  { value: 'quiet', label: 'quiet' },
  { value: 'plain', label: 'plain' },
  { value: 'loud', label: 'loud' },
]
const weights: { value: Weight; label: string; disabled?: boolean }[] = [
  { value: 'light', label: 'light' },
  { value: 'regular', label: 'regular', disabled: true },
  { value: 'bold', label: 'bold' },
]
</script>

<template>
  <div class="ui-choice-demo">
    <Choice
      v-model="tone"
      label="Tone"
      :options="tones"
    />
    <Choice
      v-model="circled"
      flavor="circle"
      label="Tone"
      :options="tones"
    />
    <Choice
      v-model="stacked"
      orientation="vertical"
      label="Tone"
      :options="tones"
    />
    <Choice
      v-model="weight"
      label="Weight"
      :options="weights"
    />
    <Choice
      v-model="circledWeight"
      flavor="circle"
      label="Weight"
      :options="weights"
    />
    <Choice
      v-model="stackedWeight"
      orientation="vertical"
      label="Weight"
      :options="weights"
    />
    <Choice
      v-model="locked"
      label="Locked"
      disabled
      :options="tones"
    />
    <Choice
      v-model="tinted"
      flavor="circle"
      color="var(--ui-fg)"
      label="Tint"
      :options="tones"
    />
  </div>
  <p class="demo-readout">
    {{ tone }} / {{ circled }} / {{ stacked }} / {{ weight }} / {{ circledWeight }} /
    {{ stackedWeight }} / {{ locked }} / {{ tinted }}
  </p>
</template>

<style scoped>
.ui-choice-demo {
  display: grid;
  gap: 24px;
  justify-items: start;
}
</style>
