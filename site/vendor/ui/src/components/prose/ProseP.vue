<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <p class="ui-prose-p"><slot /></p>
</template>

<style scoped>
.ui-prose-p {
  margin: 0 0 1em;
}
</style>
