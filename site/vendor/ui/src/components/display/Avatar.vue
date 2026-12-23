<script setup lang="ts">
import { ref, useTemplateRef, watch } from 'vue'
import Skeleton from '../feedback/Skeleton.vue'

const props = withDefaults(
  defineProps<{
    label: string
    fallback: string
    src?: string
    loading?: 'lazy' | 'eager'
    shape?: 'circle' | 'rect'
  }>(),
  { loading: 'lazy', shape: 'circle' },
)
const loaded = ref(false)
const failed = ref(false)
const image = useTemplateRef<HTMLImageElement>('image')
// SSR images may have finished before hydration installs their load listener.
watch(
  image,
  element => {
    if (element?.complete) {
      failed.value = element.naturalWidth === 0
      loaded.value = !failed.value
    }
  },
  { flush: 'post' },
)
watch(
  () => props.src,
  () => {
    loaded.value = false
    failed.value = false
  },
)
function load(event: Event): void {
  if ((event.currentTarget as HTMLImageElement).getAttribute('src') === props.src)
    loaded.value = true
}
function error(event: Event): void {
  if ((event.currentTarget as HTMLImageElement).getAttribute('src') === props.src)
    failed.value = true
}
</script>

<template>
  <Skeleton
    class="ui-avatar"
    :class="{ 'is-rect': shape === 'rect' }"
    :shape="shape === 'rect' ? 'block' : 'circle'"
    :loading="Boolean(src) && !loaded && !failed"
    role="img"
    :aria-label="label"
  >
    <span class="ui-avatar-body">
      <img
        v-if="src && !failed"
        :key="src"
        ref="image"
        :src="src"
        alt=""
        :loading="loading"
        decoding="async"
        @load="load"
        @error="error"
      />
      <span v-else>{{ fallback }}</span>
    </span>
  </Skeleton>
</template>

<style scoped>
.ui-avatar {
  box-sizing: border-box;
  display: inline-grid;
  width: 40px;
  height: 40px;
  overflow: hidden;
  border: 1px solid var(--ui-line);
  border-radius: 50%;
  vertical-align: middle;
}

.ui-avatar.is-rect {
  border-radius: var(--ui-radius);
}

.ui-avatar :deep(.ui-skeleton-content) {
  height: 100%;
}

.ui-avatar-body {
  display: grid;
  width: 100%;
  height: 100%;
  place-items: center;
  overflow: hidden;
  background: color-mix(in srgb, var(--ui-fg) 5%, transparent);
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
}

.ui-avatar-body :deep(img) {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
</style>
