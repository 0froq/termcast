<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <th class="ui-prose-th"><slot /></th>
</template>

<style scoped>
.ui-prose-th {
  padding: 10px 12px 10px 0;
  border-bottom: 1px solid var(--ui-line);
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-weight: normal;
  letter-spacing: 0.08em;
  text-align: start;
  text-transform: uppercase;
  vertical-align: top;
}
</style>
