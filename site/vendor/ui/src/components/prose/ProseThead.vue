<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <thead class="ui-prose-thead"><slot /></thead>
</template>

<style scoped>
/* The header cells carry the type. This element only names the group. */
</style>
