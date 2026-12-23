<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <table class="ui-prose-table"><slot /></table>
</template>

<style scoped>
.ui-prose-table {
  width: 100%;
  margin: 1.5em 0;
  border-collapse: collapse;
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
}
</style>
