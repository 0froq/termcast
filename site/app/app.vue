<script setup lang="ts">
import { useHead } from '#imports'
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()

useHead(() => ({
  htmlAttrs: { lang: locale.value === 'zh' ? 'zh-CN' : 'en' },
  titleTemplate: title =>
    title && title !== t('site.title') ? `${title} · ${t('site.title')}` : t('site.title'),
  meta: [{ name: 'description', content: t('site.description') }],
}))
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
