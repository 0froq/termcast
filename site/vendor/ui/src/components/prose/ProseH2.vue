<script setup lang="ts">
withDefaults(defineProps<{ mark?: boolean }>(), { mark: false })
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <h2 class="ui-prose-h2">
    <span
      v-if="mark"
      class="ui-prose-h2-mark"
      aria-hidden="true"
      ><span>#2</span></span
    >
    <slot />
  </h2>
</template>

<style scoped>
.ui-prose-h2 {
  position: relative;
  margin: 2.5em 0 0.5em;
  font-family: var(--ui-font-display);
  font-size: 32px;
  font-weight: 400;
  letter-spacing: -0.015em;
  line-height: 1.15;
}

.ui-prose-h2-mark {
  position: absolute;
  inset-block-start: 0;
  inset-inline-end: calc(100% + 0.5em);
  display: flex;
  align-items: center;
  height: 1.15em;
}

.ui-prose-h2-mark span {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0;
  line-height: 1;
}
</style>
