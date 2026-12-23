<script setup lang="ts">
import type { SidebarGroup } from '@froq/ui'
import { Sidebar } from '@froq/ui'
import { createError, queryCollection, useAsyncData, useHead, useRoute } from '#imports'
import { computed, ref, watch } from 'vue'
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
  { value: 'usage', to: link('/docs/usage'), label: t('docs.usage') },
  { value: 'recipes', to: link('/docs/recipes'), label: t('docs.recipes') },
  { value: 'changelog', to: link('/docs/changelog'), label: t('docs.changelog') },
])

const sidebarGroups = computed<SidebarGroup[]>(() => [
  {
    label: t('docs.label'),
    items: navItems.value.map(item => ({
      value: item.value,
      label: item.label,
      href: item.to,
    })),
  },
])

const activeDoc = ref(slug.value)
watch(slug, value => {
  activeDoc.value = value
})
</script>

<template>
  <div class="docs-layout">
    <aside class="docs-sidebar">
      <Sidebar
        v-model="activeDoc"
        :groups="sidebarGroups"
      >
        <template #link="{ item, props }">
          <NuxtLink
            :to="item.href ?? '/'"
            :class="props.class"
            :aria-current="props['aria-current']"
            @click="props.onClick"
            >{{ item.label }}</NuxtLink
          >
        </template>
      </Sidebar>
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
