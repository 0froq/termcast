<script setup lang="ts">
import FloatingWindow from './FloatingWindow.vue'

const rows = ['Quiet', 'Plain', 'Loud']
</script>

<template>
  <!-- The window carries no position of its own, so the demo places it in the flow: a list
       tier with rows, and a panel tier with body text. -->
  <div class="demo-grid">
    <FloatingWindow kind="list">
      <p
        v-for="row in rows"
        :key="row"
        class="demo-row"
      >
        {{ row }}
      </p>
    </FloatingWindow>
    <FloatingWindow kind="panel">
      <p class="demo-body"> A panel keeps the control radius and reads as body text. </p>
    </FloatingWindow>
  </div>
</template>

<style scoped>
.demo-grid {
  display: grid;
  gap: 24px;
  grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
  align-items: start;
}

/* Row spacing belongs to the list that fills the window, not to the window itself. */
.demo-row {
  margin: 0;
  padding: 6px 10px;
  color: var(--ui-muted);
}

.demo-row:first-child {
  color: var(--ui-fg);
}

.demo-body {
  margin: 0;
}
</style>
