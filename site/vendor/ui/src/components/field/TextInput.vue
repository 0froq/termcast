<script setup lang="ts">
import { useControlAttrs } from '../../vue'

defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    label: string
    type?: 'text' | 'email' | 'search'
  }>(),
  {
    type: 'text',
  },
)

const model = defineModel<string>({ default: '' })
const { wrapperAttrs, controlAttrs } = useControlAttrs()
</script>

<template>
  <label
    v-bind="wrapperAttrs()"
    class="ui-field"
  >
    <span class="ui-field-label">{{ label }}</span>
    <input
      v-bind="controlAttrs()"
      v-model="model"
      class="ui-field-control"
      :type="type"
    />
  </label>
</template>

<style scoped>
.ui-field-control[aria-invalid='true'] {
  border-bottom-color: var(--ui-accent);
  color: var(--ui-danger);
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

.ui-field-control {
  width: 100%;
  padding: 6px 0 3px;
  border: 0;
  border-bottom: 1px solid var(--ui-line);
  border-radius: 0;
  appearance: none;
  background: none;
  color: var(--ui-fg);
  font: inherit;
  font-family: var(--ui-font-text);
  font-size: 15px;
  transition: border-color var(--ui-dur) var(--ui-ease);
}

/* Idle hairline, 45% ink under the gaze, accent on focus: the ladder Select's value
   line uses, so one field surface behaves the same everywhere. */
.ui-field-control:where(:hover:not(:disabled)) {
  border-color: var(--ui-line-strong);
}

.ui-field-control:focus {
  border-bottom-color: var(--ui-accent);
  outline: none;
}

.ui-field-control:disabled {
  color: var(--ui-muted);
  cursor: not-allowed;
  opacity: 0.55;
}

/* A typed field keeps 16px on touch, where the platform zooms the viewport below it. */
@media (hover: none) {
  .ui-field-control {
    font-size: 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ui-field-control {
    transition: none;
  }
}
</style>
