<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <tbody class="ui-prose-tbody"><slot /></tbody>
</template>

<style scoped>
/* The cells carry the rules. This element only names the group. */
</style>
