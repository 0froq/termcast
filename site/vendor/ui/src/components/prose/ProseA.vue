<script setup lang="ts">
defineSlots<{ default?: () => unknown }>()
</script>

<template>
  <a class="ui-prose-a"><slot /></a>
</template>

<style scoped>
.ui-prose-a {
  color: inherit;
  text-decoration: underline;
  text-decoration-color: var(--ui-faint);
  text-underline-offset: 3px;
  transition: text-decoration-color var(--ui-dur) var(--ui-ease);
}

.ui-prose-a:hover {
  text-decoration-color: var(--ui-fg);
}

@media (prefers-reduced-motion: reduce) {
  .ui-prose-a {
    transition: none;
  }
}
</style>
