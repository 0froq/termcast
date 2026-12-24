<script setup lang="ts">
import { useHead, useSeoMeta } from '#imports'
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()

useHead(() => ({
  htmlAttrs: { lang: locale.value === 'zh' ? 'zh-CN' : 'en' },
  titleTemplate: title =>
    title && title !== t('site.title') ? `${title} · ${t('site.title')}` : t('site.title'),
  meta: [{ name: 'description', content: t('site.description') }],
}))

useSeoMeta({
  ogType: 'website',
  ogSiteName: 'termcast',
  ogTitle: () => `${t('site.title')} · ${t('home.title')}`,
  ogDescription: () => t('site.description'),
  ogImage: 'https://termcast.froq.me/og.png',
  ogImageWidth: 1200,
  ogImageHeight: 630,
  ogImageAlt: () => t('home.title'),
  ogLocale: () => (locale.value === 'zh' ? 'zh_CN' : 'en_US'),
  twitterCard: 'summary_large_image',
  twitterTitle: () => `${t('site.title')} · ${t('home.title')}`,
  twitterDescription: () => t('site.description'),
  twitterImage: 'https://termcast.froq.me/og.png',
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
