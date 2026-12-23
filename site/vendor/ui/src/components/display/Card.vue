<script setup lang="ts">
defineSlots<{
  header?: () => unknown
  default?: () => unknown
  footer?: () => unknown
}>()
</script>

<template>
  <div class="ui-card">
    <div
      v-if="$slots.header"
      class="ui-card-header"
    >
      <slot name="header" />
    </div>
    <div class="ui-card-body">
      <slot />
    </div>
    <div
      v-if="$slots.footer"
      class="ui-card-footer"
    >
      <slot name="footer" />
    </div>
  </div>
</template>

<style scoped>
.ui-card {
  display: flex;
  flex-direction: column;
  gap: 0.75em;
  overflow: hidden;
  padding: 1em 1.25em;
  border: 1px solid var(--ui-line-strong);
  border-radius: var(--ui-radius-lg);
  background: var(--ui-bg);
  box-shadow: 0 2px 0 var(--ui-line-strong);
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  transition: transform var(--ui-dur) var(--ui-ease);
}

.ui-card:hover {
  transform: translateY(-2px);
}

.ui-card-header > :deep(:first-child),
.ui-card-body > :deep(:first-child),
.ui-card-footer > :deep(:first-child) {
  margin-top: 0;
}

.ui-card-header > :deep(:last-child),
.ui-card-body > :deep(:last-child),
.ui-card-footer > :deep(:last-child) {
  margin-bottom: 0;
}

@media (prefers-reduced-motion: reduce) {
  .ui-card {
    transition: none;
  }

  .ui-card:hover {
    transform: none;
  }
}
</style>
