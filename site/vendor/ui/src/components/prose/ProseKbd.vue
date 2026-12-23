<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <kbd class="ui-prose-kbd"><slot /></kbd>
</template>

<style scoped>
.ui-prose-kbd {
  display: inline-block;
  padding: 0.25em 0.5em;
  border: 1px solid var(--ui-line-strong);
  border-radius: var(--ui-radius);
  background: var(--ui-faint);
  box-shadow: 0 1px 0 var(--ui-line-strong);
  color: var(--ui-fg);
  font-family: var(--ui-font-meta);
  font-size: 0.75em;
  line-height: 1;
  white-space: nowrap;
  vertical-align: 0.05em;
}
</style>
