<script setup lang="ts">
import { DialogClose, DialogDescription, DialogTitle } from 'reka-ui'

withDefaults(
  defineProps<{
    title?: string
    description?: string
    /** Required whenever `renderClose` renders the button. */
    closeLabel?: string
    renderClose?: boolean
  }>(),
  { renderClose: true },
)
</script>

<template>
  <div
    class="ui ui-dialog-content"
    :class="{ 'ui-dialog-has-close': renderClose }"
  >
    <header class="ui-dialog-header">
      <DialogTitle class="ui-dialog-title">{{ title }}</DialogTitle>
      <DialogDescription
        v-if="description"
        class="ui-dialog-description"
      >
        {{ description }}
      </DialogDescription>
    </header>
    <DialogClose
      v-if="renderClose"
      class="ui-overlay-close"
      :aria-label="closeLabel"
    >
      <span
        class="ui-overlay-cross"
        aria-hidden="true"
      />
    </DialogClose>
    <div
      v-if="$slots.default"
      class="ui-dialog-body"
    >
      <slot />
    </div>
    <footer
      v-if="$slots.footer"
      class="ui-dialog-footer"
      ><slot name="footer"
    /></footer>
  </div>
</template>

<style scoped>
.ui-dialog-content {
  box-sizing: border-box;
  position: fixed;
  top: 50%;
  left: 50%;
  z-index: 1001;
  width: min(32rem, calc(100vw - 32px));
  max-height: calc(100dvh - 32px);
  overflow-y: auto;
  padding: 24px;
  border: 1px solid var(--ui-line-strong);
  border-radius: var(--ui-radius);
  background: var(--ui-bg);
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
  box-shadow: none;
  transform: translate(-50%, -50%);
}

.ui-dialog-title {
  margin: 0;
  font-family: var(--ui-font-display);
  font-size: 28px;
  font-weight: normal;
  line-height: 1.2;
}

/* Only a frame with the corner close needs the title to stop short of it. */
.ui-dialog-has-close .ui-dialog-title {
  padding-inline-end: 32px;
}

.ui-dialog-description {
  margin: 8px 0 0;
  color: var(--ui-muted);
  font-size: 14px;
}

.ui-dialog-body {
  margin-block: 24px;
}

.ui-dialog-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: end;
  gap: 16px;
  padding-block-start: 16px;
  border-top: 1px solid var(--ui-line);
}

.ui-overlay-close {
  position: absolute;
  top: 14px;
  inset-inline-end: 14px;
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  padding: 0;
  border: 0;
  background: none;
  color: var(--ui-muted);
  font: inherit;
  cursor: pointer;
}

.ui-overlay-close:hover {
  color: var(--ui-fg);
}

.ui-overlay-cross {
  position: relative;
  display: block;
  width: 14px;
  height: 14px;
}

.ui-overlay-cross::before,
.ui-overlay-cross::after {
  position: absolute;
  top: 50%;
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-overlay-cross::before {
  transform: rotate(45deg);
}

.ui-overlay-cross::after {
  transform: rotate(-45deg);
}

.ui-overlay-close:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 4px;
}

.ui-dialog-content:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: -1px;
}
</style>

<!-- The backdrop and the text trigger belong to every modal that embeds the frame, and
   the overlay element is rendered by each modal rather than by the frame, so these
   rules are unscoped: scoping them would leave AlertDialog's backdrop without the
   dim animation. -->
<style>
.ui-overlay-trigger {
  padding: 0 0 1px;
  border: 0;
  border-bottom: 1px solid currentColor;
  background: none;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: inherit;
  cursor: pointer;
}

.ui-overlay-trigger:disabled {
  color: var(--ui-muted);
  cursor: not-allowed;
}

.ui-overlay-trigger:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 4px;
}

.ui-dialog-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: var(--ui-scrim);
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
}

.ui-dialog-overlay.is-dim {
  -webkit-backdrop-filter: none;
  backdrop-filter: none;
}

.ui-dialog-overlay[data-state='open'] {
  animation: ui-dialog-dim-in var(--ui-dur) var(--ui-ease) both;
}

.ui-dialog-overlay[data-state='closed'] {
  animation: ui-dialog-dim-out var(--ui-dur) var(--ui-ease) both;
}

@keyframes ui-dialog-dim-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

@keyframes ui-dialog-dim-out {
  from {
    opacity: 1;
  }
  to {
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ui-dialog-overlay[data-state] {
    animation: none;
  }
}

@media (prefers-reduced-transparency: reduce) {
  .ui-dialog-overlay {
    -webkit-backdrop-filter: none;
    backdrop-filter: none;
  }
}
</style>
