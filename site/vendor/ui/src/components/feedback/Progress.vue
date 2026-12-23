<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    label: string
    value?: number
    max?: number
  }>(),
  { max: 100 },
)
const maximum = computed(() => (Number.isFinite(props.max) && props.max > 0 ? props.max : 100))
const current = computed(() =>
  props.value === undefined || !Number.isFinite(props.value)
    ? undefined
    : Math.min(maximum.value, Math.max(0, props.value)),
)
</script>

<template>
  <span
    class="ui-progress"
    :class="{ 'is-indeterminate': current === undefined }"
  >
    <progress
      class="ui-progress-native"
      :aria-label="label"
      :value="current"
      :max="maximum"
    />
    <span
      v-if="current === undefined"
      class="ui-progress-run"
      aria-hidden="true"
    />
  </span>
</template>

<style scoped>
.ui-progress {
  position: relative;
  display: block;
  overflow: hidden;
  width: 100%;
  height: 4px;
  border-radius: var(--ui-radius);
}

.ui-progress-native {
  display: block;
  width: 100%;
  height: 4px;
  overflow: hidden;
  border: 0;
  border-radius: var(--ui-radius);
  appearance: none;
  background: var(--ui-line);
  color: var(--ui-accent);
  accent-color: var(--ui-accent);
}

.ui-progress-native::-webkit-progress-bar {
  background: var(--ui-line);
}

.ui-progress-native::-webkit-progress-value {
  background: var(--ui-accent);
}

.ui-progress-native::-moz-progress-bar {
  background: var(--ui-accent);
}

/* Native progress does not advance a CSS animation, so the traveling mark is a sibling. */
.ui-progress.is-indeterminate .ui-progress-native {
  background: var(--ui-line);
}

.ui-progress.is-indeterminate .ui-progress-native::-webkit-progress-bar {
  background: var(--ui-line);
}

.ui-progress-run {
  position: absolute;
  inset-block: 0;
  left: 0;
  width: 28%;
  background: linear-gradient(90deg, transparent, var(--ui-accent), transparent);
  animation: ui-progress-travel 1.6s linear infinite;
}

@media (prefers-reduced-motion: reduce) {
  .ui-progress-run {
    animation: none;
  }
}

@keyframes ui-progress-travel {
  from {
    transform: translateX(-100%);
  }

  to {
    /* 100 / 28: the mark's own width, so it leaves the track before the loop restarts. */
    transform: translateX(357.143%);
  }
}
</style>
