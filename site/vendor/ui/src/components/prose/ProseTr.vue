<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <tr class="ui-prose-tr"><slot /></tr>
</template>

<style scoped>
/* The cells carry the rules. This element only groups them into a row. */
</style>
