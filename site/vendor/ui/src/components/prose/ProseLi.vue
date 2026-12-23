<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <li class="ui-prose-li"><slot /></li>
</template>

<style scoped>
.ui-prose-li {
  margin: 0.25em 0;
}
</style>
