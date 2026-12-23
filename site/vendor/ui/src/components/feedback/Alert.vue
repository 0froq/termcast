<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    title?: string
    announcement?: 'polite' | 'assertive' | 'off'
    dismissLabel?: string
  }>(),
  { announcement: 'polite' },
)
const emit = defineEmits<{ dismiss: [] }>()
</script>

<template>
  <div
    class="ui-alert"
    :role="
      props.announcement === 'off'
        ? undefined
        : props.announcement === 'assertive'
          ? 'alert'
          : 'status'
    "
    :aria-atomic="props.announcement === 'off' ? undefined : true"
  >
    <div class="ui-alert-content">
      <p
        v-if="title"
        class="ui-alert-title"
      >
        {{ title }}
      </p>
      <div class="ui-alert-description">
        <slot />
      </div>
    </div>
    <button
      v-if="dismissLabel"
      type="button"
      class="ui-alert-dismiss"
      :aria-label="dismissLabel"
      @click="emit('dismiss')"
    >
      <span
        class="ui-alert-cross"
        aria-hidden="true"
      />
    </button>
  </div>
</template>

<style scoped>
.ui-alert {
  display: flex;
  align-items: start;
  gap: 20px;
  padding: 16px 20px;
  border: 1px solid var(--ui-line);
  border-inline-start-color: var(--ui-accent);
  border-radius: var(--ui-radius);
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
}

.ui-alert-content {
  flex: 1;
  min-width: 0;
}

.ui-alert-title {
  margin: 0 0 6px;
  font: inherit;
}

.ui-alert-description {
  color: var(--ui-muted);
  line-height: 1.5;
}

.ui-alert-description > :deep(:first-child) {
  margin-top: 0;
}

.ui-alert-description > :deep(:last-child) {
  margin-bottom: 0;
}

.ui-alert-dismiss {
  display: inline-grid;
  flex: none;
  width: 28px;
  height: 28px;
  padding: 0;
  place-items: center;
  border: 0;
  background: none;
  color: var(--ui-muted);
  cursor: pointer;
  font: inherit;
  transition: color var(--ui-dur) var(--ui-ease);
}

.ui-alert-dismiss:hover {
  color: var(--ui-fg);
}

.ui-alert-cross {
  position: relative;
  display: block;
  width: 14px;
  height: 14px;
}

.ui-alert-cross::before,
.ui-alert-cross::after {
  position: absolute;
  top: 50%;
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-alert-cross::before {
  transform: rotate(45deg);
}

.ui-alert-cross::after {
  transform: rotate(-45deg);
}

.ui-alert-dismiss:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 4px;
}

@media (prefers-reduced-motion: reduce) {
  .ui-alert-dismiss {
    transition: none;
  }
}
</style>
