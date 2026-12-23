<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <ul class="ui-prose-ul">
    <slot />
  </ul>
</template>

<style scoped>
.ui-prose-ul {
  margin: 0 0 1em;
  padding-inline-start: 1.25em;
}

.ui-prose-ul > :deep(:first-child) {
  margin-top: 0;
}

.ui-prose-ul > :deep(:last-child) {
  margin-bottom: 0;
}
</style>
