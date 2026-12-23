<script setup lang="ts">
withDefaults(defineProps<{ mark?: boolean }>(), { mark: false })
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <h4 class="ui-prose-h4">
    <span
      v-if="mark"
      class="ui-prose-h4-mark"
      aria-hidden="true"
      ><span>#4</span></span
    >
    <slot />
  </h4>
</template>

<style scoped>
.ui-prose-h4 {
  position: relative;
  margin: 1.75em 0 0.5em;
  font-family: var(--ui-font-display);
  font-size: 24px;
  font-weight: 400;
  line-height: 1.4;
}

.ui-prose-h4-mark {
  position: absolute;
  inset-block-start: 0;
  inset-inline-end: calc(100% + 0.5em);
  display: flex;
  align-items: center;
  height: 1.4em;
}

.ui-prose-h4-mark span {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  line-height: 1;
}
</style>
