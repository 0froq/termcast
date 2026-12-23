<script setup lang="ts">
import { computed } from 'vue'
import { highlight } from '../../vue'

const props = defineProps<{ code?: string; language?: string }>()
defineSlots<{ default?: () => unknown }>()
const spans = computed(() =>
  props.code !== undefined ? highlight(props.code, props.language) : undefined,
)
</script>

<template>
  <pre class="ui-prose-pre"><code v-if="spans"><span
      v-for="(span, index) in spans"
      :key="index"
      :style="span.color ? { color: span.color } : undefined"
      >{{ span.text }}</span></code><slot v-else /></pre>
</template>

<style scoped>
.ui-prose-pre {
  margin: 1.5em 0;
  padding: 16px 18px;
  border: 1px solid var(--ui-line);
  border-radius: var(--ui-radius);
  background: var(--ui-bg);
  font-family: var(--ui-font-meta);
  font-size: 13.5px;
  line-height: 1.6;
  overflow-x: auto;
}

.ui-prose-pre code {
  font: inherit;
}
</style>
