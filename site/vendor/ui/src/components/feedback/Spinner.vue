<script setup lang="ts">
defineProps<{ label: string }>()
</script>

<template>
  <span
    class="ui-spinner"
    role="status"
    :aria-label="label"
  >
    <svg
      class="ui-spinner-ring"
      viewBox="0 0 16 16"
      aria-hidden="true"
    >
      <circle
        class="ui-spinner-track"
        cx="8"
        cy="8"
        r="6.5"
      />
      <circle
        class="ui-spinner-arc"
        cx="8"
        cy="8"
        r="6.5"
      />
    </svg>
  </span>
</template>

<style scoped>
.ui-spinner {
  display: inline-flex;
  width: 1em;
  height: 1em;
  color: var(--ui-accent);
  vertical-align: middle;
}

.ui-spinner-ring {
  display: block;
  width: 100%;
  height: 100%;
  animation: ui-spinner-turn 0.9s linear infinite;
}

.ui-spinner-track,
.ui-spinner-arc {
  fill: none;
  stroke-width: 1;
}

.ui-spinner-track {
  stroke: var(--ui-line);
}

.ui-spinner-arc {
  stroke: currentColor;
  stroke-linecap: round;
  stroke-dasharray: 12 29;
}

@media (prefers-reduced-motion: reduce) {
  .ui-spinner-ring {
    animation: none;
  }
}

@keyframes ui-spinner-turn {
  to {
    transform: rotate(360deg);
  }
}
</style>
