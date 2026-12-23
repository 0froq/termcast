<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <strong class="ui-prose-strong"><slot /></strong>
</template>

<style scoped>
.ui-prose-strong {
  color: var(--ui-fg);
  font-weight: 500;
}
</style>
