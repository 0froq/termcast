<script setup lang="ts">
/**
 * The window a layer opens from its control. It owns the surface: hairline ring,
 * background, layer order, type. It owns nothing about placement, because the popper
 * that renders it with `as-child` supplies position, side, and open state as attributes.
 * Size, scrolling, and any chrome of its own stay with the component, which passes a class.
 * Panel padding does not: every panel reads the same 0.5em block and 1em inline, and a
 * component that must clear its own chrome raises `--ui-panel-inline-end`.
 */
defineOptions({ inheritAttrs: false })

defineProps<{
  /** `list` is the control-tier list (Menu, Select, Combobox): radius 0, meta type, a
   *  scrolling viewport. `panel` is every other floating surface: control radius, body type,
   *  0.5em block padding and 1em inline padding. */
  kind: 'list' | 'panel'
}>()
</script>

<template>
  <div
    v-bind="$attrs"
    class="ui ui-window"
    :class="`is-${kind}`"
  >
    <slot />
  </div>
</template>

<style scoped>
/* The `.ui` class above is deliberate: a portaled window has to carry its own token scope. */
.ui-window {
  /* Inline end matches the 1em start. A panel with corner chrome sets its own. */
  --ui-panel-inline-end: 1em;

  box-sizing: border-box;
  z-index: 1001;
  border: 0;
  border-radius: 0;
  background: var(--ui-bg);
  box-shadow: 0 0 0 1px var(--ui-line);
  color: var(--ui-fg);
  outline: none;
}

.ui-window.is-list {
  min-width: min(9.5rem, calc(100vw - 24px));
  max-width: calc(100vw - 24px);
  max-height: calc(100dvh - 24px);
  padding: 4px 0;
  overflow-y: auto;
  font: 12px/1.4 var(--ui-font-meta);
}

.ui-window.is-panel {
  border-radius: var(--ui-radius);
  padding-block: 0.5em;
  padding-inline: 1em var(--ui-panel-inline-end);
  font: 14px/1.5 var(--ui-font-text);
}
</style>
