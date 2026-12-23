<script setup lang="ts">
import { computed } from 'vue'
import { useControlAttrs } from '../../vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(
  defineProps<{
    label: string
    min?: number
    max?: number
    step?: number | 'any'
  }>(),
  { min: 0, max: 100, step: 1 },
)
const model = defineModel<number>({ default: 50 })
const { wrapperAttrs, controlAttrs } = useControlAttrs()
const minimum = computed(() => (Number.isFinite(props.min) ? props.min : 0))
const maximum = computed(() =>
  Number.isFinite(props.max) ? Math.max(minimum.value, props.max) : Math.max(minimum.value, 100),
)
const increment = computed(() =>
  props.step === 'any' ? 'any' : Number.isFinite(props.step) && props.step > 0 ? props.step : 1,
)
const value = computed(() =>
  Number.isFinite(model.value)
    ? Math.min(maximum.value, Math.max(minimum.value, model.value))
    : minimum.value / 2 + maximum.value / 2,
)
function update(event: Event): void {
  const next = (event.currentTarget as HTMLInputElement).valueAsNumber
  if (Number.isFinite(next)) model.value = next
}
/** How far along the track the thumb sits, for the filled part of the line. */
const filled = computed(() => {
  const span = maximum.value - minimum.value
  return span > 0 ? ((value.value - minimum.value) / span) * 100 : 0
})
/** The readout keeps two decimals at most, so `step="any"` does not print noise. */
const readout = computed(() => String(Math.round(value.value * 100) / 100))
</script>

<template>
  <label
    v-bind="wrapperAttrs()"
    class="ui-field"
  >
    <span class="ui-slider-head">
      <span class="ui-field-label">{{ label }}</span>
      <!-- The input announces its own value, so the readout is for the eye only. -->
      <span
        class="ui-slider-readout"
        aria-hidden="true"
        >{{ readout }}</span
      >
    </span>
    <input
      v-bind="controlAttrs()"
      class="ui-slider-control"
      type="range"
      :value="value"
      :min="minimum"
      :max="maximum"
      :step="increment"
      :style="{ '--ui-slider-filled': `${filled}%` }"
      @input="update"
    />
  </label>
</template>

<style scoped>
/* One hairline track, the reached part in 45% ink, and the library's accent capsule
   as the thumb. The capsule is grabbed: it grows on the gaze and stretches while the
   pointer holds it, so the only oversized shape in the library is the one you drag. */
.ui-slider-control {
  --ui-slider-filled: 0%;

  box-sizing: border-box;
  width: 100%;
  height: 24px;
  margin: 0;
  appearance: none;
  background: transparent;
  cursor: pointer;
}

.ui-slider-control::-webkit-slider-runnable-track {
  height: 1px;
  background: linear-gradient(
    to right,
    var(--ui-line-strong) var(--ui-slider-filled),
    var(--ui-line) var(--ui-slider-filled)
  );
}

.ui-slider-control::-moz-range-track {
  height: 1px;
  background: var(--ui-line);
}

.ui-slider-control::-moz-range-progress {
  height: 1px;
  background: var(--ui-line-strong);
}

.ui-slider-control::-webkit-slider-thumb {
  width: 3px;
  height: 14px;
  margin-block-start: -7px;
  border: 0;
  border-radius: var(--ui-radius-sm);
  appearance: none;
  background: var(--ui-accent);
  transition: transform var(--ui-dur) var(--ui-ease);
}

.ui-slider-control::-moz-range-thumb {
  width: 3px;
  height: 14px;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: var(--ui-accent);
  transition: transform var(--ui-dur) var(--ui-ease);
}

/* The capsule grows from its own centre. Changing the height instead pushed the top
   and the bottom apart at different rates, because the centring margin snapped while
   the height animated. */
.ui-slider-control:hover:not(:disabled)::-webkit-slider-thumb {
  transform: scaleY(1.3);
}

.ui-slider-control:hover:not(:disabled)::-moz-range-thumb {
  transform: scaleY(1.3);
}

.ui-slider-control:active:not(:disabled)::-webkit-slider-thumb {
  transform: scaleY(1.6);
}

.ui-slider-control:active:not(:disabled)::-moz-range-thumb {
  transform: scaleY(1.6);
}

.ui-slider-control:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 4px;
}

.ui-slider-control:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

.ui-slider-control:disabled::-webkit-slider-thumb {
  background: var(--ui-muted);
}

.ui-slider-control:disabled::-moz-range-thumb {
  background: var(--ui-muted);
}

.ui-slider-head {
  display: flex;
  gap: 8px;
  align-items: baseline;
  justify-content: space-between;
}

.ui-slider-readout {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.ui-field {
  display: grid;
  gap: 8px;
  max-width: 20rem;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
</style>
