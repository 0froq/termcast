<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ text: string }>()
const { t } = useI18n()
const copied = ref(false)
let timer: number | undefined

async function copy(): Promise<void> {
  try {
    await navigator.clipboard.writeText(props.text)
    copied.value = true
    window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      copied.value = false
    }, 1600)
  } catch {
    copied.value = false
  }
}
</script>

<template>
  <button
    type="button"
    class="copy-button"
    :aria-label="copied ? t('home.copied') : t('home.copy')"
    @click="copy"
  >
    {{ copied ? t('home.copied') : t('home.copy') }}
  </button>
</template>
