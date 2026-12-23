<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <td class="ui-prose-td"><slot /></td>
</template>

<style scoped>
.ui-prose-td {
  padding: 10px 12px 10px 0;
  border-bottom: 1px solid var(--ui-line);
  text-align: start;
  vertical-align: top;
}
</style>
