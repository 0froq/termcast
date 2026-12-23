<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <div class="ui-prose"><slot /></div>
</template>

<style scoped>
.ui-prose {
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 16px;
  line-height: 1.7;
}

.ui-prose > :deep(:first-child) {
  margin-top: 0;
}

.ui-prose > :deep(:last-child) {
  margin-bottom: 0;
}

@media (prefers-reduced-motion: reduce) {
  .ui-prose :deep(a) {
    transition: none;
  }
}
</style>
