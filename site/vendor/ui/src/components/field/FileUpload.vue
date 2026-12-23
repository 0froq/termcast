<script setup lang="ts">
import { ref, useTemplateRef, watch } from 'vue'
import { fileKind, fileSize } from '../../core'
import { useControlAttrs } from '../../vue'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  label: string
  /** The action that fills the empty box, for example "Choose a file". */
  chooseText: string
  /** What the field takes, printed under the action. */
  hint?: string
  /** Accessible name of the remove button. */
  clearLabel: string
  multiple?: boolean
  resetKey?: string | number
}>()
const emit = defineEmits<{ change: [files: File[]] }>()
const input = useTemplateRef<HTMLInputElement>('input')
const { wrapperAttrs, controlAttrs } = useControlAttrs()
const files = ref<File[]>([])
function change(event: Event): void {
  files.value = Array.from((event.currentTarget as HTMLInputElement).files ?? [])
  emit('change', files.value)
}
function clear(): void {
  if (input.value) input.value.value = ''
  files.value = []
  emit('change', [])
}
watch(() => props.resetKey, clear)
defineExpose({ clear })
</script>

<template>
  <label
    v-bind="wrapperAttrs()"
    class="ui-field"
  >
    <span class="ui-field-label">{{ label }}</span>
    <!-- One box for both states. Empty it is a dashed target, which is what dashed
         means here; filled it closes to a solid line and lists what arrived. The
         native input lies over the whole box, so a click anywhere, a drop and the
         keyboard all reach the real control. -->
    <span
      class="ui-file-frame"
      :class="{ 'is-filled': files.length > 0 }"
    >
      <input
        ref="input"
        v-bind="controlAttrs()"
        class="ui-file-input"
        type="file"
        :multiple="multiple"
        @change="change"
      />
      <!-- Both states stay mounted so the box can animate between them. The one
           that is collapsed is zero height and hidden from the a11y tree, so the
           label never announces the state you cannot see. -->
      <span
        class="ui-file-collapse"
        :class="{ 'is-collapsed': files.length > 0 }"
        :aria-hidden="files.length > 0 || undefined"
      >
        <span class="ui-file-empty">
          <span class="ui-file-choose">{{ chooseText }}</span>
          <span
            v-if="hint"
            class="ui-file-hint"
            >{{ hint }}</span
          >
        </span>
      </span>
      <span
        class="ui-file-collapse"
        :class="{ 'is-collapsed': files.length === 0 }"
        :aria-hidden="files.length === 0 || undefined"
      >
        <span class="ui-file-list">
          <span
            v-for="file in files"
            :key="`${file.name}:${file.size}:${file.lastModified}`"
            class="ui-file-row"
          >
            <span
              class="ui-file-kind"
              aria-hidden="true"
              >{{ fileKind(file.name) }}</span
            >
            <span class="ui-file-name">{{ file.name }}</span>
            <span class="ui-file-size">{{ fileSize(file.size) }}</span>
          </span>
        </span>
      </span>
      <button
        type="button"
        class="ui-file-clear"
        :aria-label="clearLabel"
        :aria-hidden="files.length === 0 || undefined"
        @click.stop.prevent="clear"
      >
        <span
          class="ui-file-cross"
          aria-hidden="true"
        />
      </button>
    </span>
  </label>
</template>

<style scoped>
.ui-field {
  display: grid;
  gap: 8px;
  max-width: 26rem;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.ui-file-frame {
  position: relative;
  display: grid;
  padding: 0.9em 1em;
  border: 1px dashed var(--ui-line);
  border-radius: var(--ui-radius);
  background: none;
  font-family: var(--ui-font-text);
  font-size: 15px;
  line-height: 1.5;
  transition:
    padding var(--ui-dur) var(--ui-ease),
    border-color var(--ui-dur) var(--ui-ease),
    background-color var(--ui-dur) var(--ui-ease);
}

/* A height the browser can animate: the row track goes from one fraction to zero while
   the content keeps its own size and gets clipped. */
.ui-file-collapse {
  display: grid;
  grid-template-rows: 1fr;
  transition: grid-template-rows var(--ui-dur) var(--ui-ease);
}

.ui-file-collapse.is-collapsed {
  grid-template-rows: 0fr;
}

.ui-file-collapse > * {
  min-height: 0;
  overflow: hidden;
  transition: opacity var(--ui-dur) var(--ui-ease);
}

.ui-file-collapse.is-collapsed > * {
  opacity: 0;
}

.ui-file-empty {
  display: grid;
  gap: 0.3em;
}

.ui-file-list {
  display: grid;
  gap: 0.3em;
}

.ui-file-frame:hover {
  border-color: var(--ui-line-strong);
}

.ui-file-frame:focus-within {
  border-color: var(--ui-accent);
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

/* A file is here, so the target has done its job: the outline closes. */
.ui-file-frame.is-filled {
  border-style: solid;
  border-color: var(--ui-line);
}

.ui-file-frame.is-filled:hover {
  border-color: var(--ui-line-strong);
}

.ui-file-input {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  cursor: pointer;
}

.ui-file-input:disabled {
  cursor: not-allowed;
}

.ui-field:has(.ui-file-input:disabled) .ui-file-frame {
  border-color: var(--ui-line);
  cursor: not-allowed;
  opacity: 0.55;
}

.ui-file-choose {
  color: var(--ui-fg);
  pointer-events: none;
}

.ui-file-hint {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.04em;
  pointer-events: none;
}

.ui-file-row {
  display: flex;
  gap: 0.6em;
  align-items: center;
  min-width: 0;
  pointer-events: none;
}

/* The badge is the only thing that says at a glance what arrived. Two to five
   letters, monospace, in the quietest frame the library draws. */
.ui-file-kind {
  flex: 0 0 auto;
  min-width: 2.9em;
  padding: 0.15em 0.3em;
  border: 1px solid var(--ui-line);
  border-radius: var(--ui-radius-sm);
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-weight: 400;
  letter-spacing: 0.06em;
  text-align: center;
}

.ui-file-name {
  overflow: hidden;
  flex: 1;
  color: var(--ui-fg);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ui-file-size {
  flex: 0 0 auto;
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.ui-file-clear {
  position: absolute;
  inset-block-start: 0.55em;
  inset-inline-end: 0.55em;
  display: grid;
  width: 28px;
  height: 28px;
  padding: 0;
  place-items: center;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: none;
  color: var(--ui-muted);
  cursor: pointer;
  transition:
    color var(--ui-dur) var(--ui-ease),
    opacity var(--ui-dur) var(--ui-ease);
}

.ui-file-frame:not(.is-filled) .ui-file-clear {
  opacity: 0;
  pointer-events: none;
}

.ui-file-clear:hover,
.ui-file-clear:focus-visible {
  color: var(--ui-fg);
}

.ui-file-clear:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

.ui-file-cross {
  position: relative;
  display: block;
  width: 14px;
  height: 14px;
}

.ui-file-cross::before,
.ui-file-cross::after {
  position: absolute;
  top: 50%;
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-file-cross::before {
  transform: rotate(45deg);
}

.ui-file-cross::after {
  transform: rotate(-45deg);
}

/* The remove action needs room the file row does not use. */
.ui-file-frame.is-filled {
  padding-inline-end: 3em;
}

@media (prefers-reduced-motion: reduce) {
  .ui-file-collapse,
  .ui-file-collapse > *,
  .ui-file-frame,
  .ui-file-clear {
    transition: none;
  }
}
</style>
