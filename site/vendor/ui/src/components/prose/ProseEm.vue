<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <em class="ui-prose-em"><slot /></em>
</template>

<style scoped>
.ui-prose-em {
  font-style: italic;
}
</style>
