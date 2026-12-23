<script setup lang="ts">
withDefaults(defineProps<{ mark?: boolean }>(), { mark: false })
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <h1 class="ui-prose-h1">
    <span
      v-if="mark"
      class="ui-prose-h1-mark"
      aria-hidden="true"
      ><span>#1</span></span
    >
    <slot />
  </h1>
</template>

<style scoped>
.ui-prose-h1 {
  position: relative;
  margin: 0 0 0.5em;
  font-family: var(--ui-font-display);
  font-size: 40px;
  font-weight: 400;
  letter-spacing: -0.02em;
  line-height: 1.1;
}

.ui-prose-h1-mark {
  position: absolute;
  inset-block-start: 0;
  inset-inline-end: calc(100% + 0.5em);
  display: flex;
  align-items: center;
  height: 1.1em;
}

.ui-prose-h1-mark span {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0;
  line-height: 1;
}
</style>
