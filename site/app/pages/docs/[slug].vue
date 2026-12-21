<script setup lang="ts">
import { createError, queryCollection, useAsyncData, useHead, useRoute } from '#imports'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useContentPath } from '../../composables/useContentPath'
import { useSiteLink } from '../../composables/useSiteLink'

const route = useRoute()
const { locale, t } = useI18n()
const contentPath = useContentPath()
const link = useSiteLink()
const slug = computed(() => String(route.params.slug || ''))

const { data: doc } = await useAsyncData(
  () => `doc-${locale.value}-${slug.value}`,
  () =>
    queryCollection('docs')
      .path(contentPath(`/docs/${slug.value}`))
      .first(),
)

if (!doc.value) {
  throw createError({ statusCode: 404, statusMessage: t('docs.notFound'), fatal: true })
}

useHead(() => ({
  title: doc.value?.title || t('docs.label'),
  meta: [{ name: 'description', content: doc.value?.description || t('site.description') }],
}))

const navItems = computed(() => [
  { to: link('/docs/usage'), label: t('docs.usage') },
  { to: link('/docs/recipes'), label: t('docs.recipes') },
  { to: link('/docs/changelog'), label: t('docs.changelog') },
])
</script>

<template>
  <div class="docs-layout">
    <aside class="docs-sidebar">
      <p class="sidebar-label">
        {{ t('docs.label') }}
      </p>
      <nav class="sidebar-nav">
        <NuxtLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          :class="{ 'is-active': route.path === item.to }"
        >
          {{ item.label }}
        </NuxtLink>
      </nav>
      <NuxtLink
        class="sidebar-back"
        :to="link('/')"
        >← {{ t('docs.backHome') }}</NuxtLink
      >
    </aside>

    <article
      v-if="doc"
      class="docs-article"
    >
      <p class="eyebrow">
        {{ t('docs.label') }}
      </p>
      <h1>{{ doc.title }}</h1>
      <p
        v-if="doc.description"
        class="docs-lede"
      >
        {{ doc.description }}
      </p>
      <ContentRenderer
        :value="doc"
        class="prose"
      />
    </article>
  </div>
</template>
