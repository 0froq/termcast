<script setup lang="ts">
import type { ChoiceOption, NavigationItem } from '@froq/ui'
import { Navigation, ScrollSelect } from '@froq/ui'
import { useRoute, useRouter, useSwitchLocalePath } from '#imports'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t, locale } = useI18n()
const link = useSiteLink()
const route = useRoute()
const router = useRouter()
const switchLocalePath = useSwitchLocalePath()

const navItems = computed<NavigationItem[]>(() => [
  { value: 'docs', label: t('nav.docs'), href: link('/docs/usage') },
  { value: 'recipes', label: t('nav.recipes'), href: link('/docs/recipes') },
  { value: 'changelog', label: t('nav.changelog'), href: link('/docs/changelog') },
  { value: 'github', label: t('nav.github'), href: 'https://github.com/0froq/termcast' },
])

const activeNav = computed({
  get: () => navItems.value.find(item => item.href === route.path)?.value ?? '',
  set: () => {},
})

const localeOptions: ChoiceOption[] = [
  { value: 'en', label: 'EN' },
  { value: 'zh', label: '中文' },
]

const pendingLocale = ref(false)
const language = computed({
  get: () => locale.value,
  set: async value => {
    if (value === locale.value) return
    pendingLocale.value = true
    try {
      await router.push(switchLocalePath(value))
    } finally {
      pendingLocale.value = false
    }
  },
})
</script>

<template>
  <header class="site-header">
    <div class="site-header-inner">
      <NuxtLink
        class="brand"
        :to="link('/')"
        :aria-label="t('site.title')"
      >
        <span
          class="brand-cursor"
          aria-hidden="true"
        />
        <span>termcast</span>
      </NuxtLink>

      <Navigation
        v-model="activeNav"
        class="site-nav"
        :items="navItems"
        :aria-label="t('nav.menu')"
      >
        <template #link="{ item, props }">
          <a
            v-if="item.href?.startsWith('http')"
            :class="props.class"
            :href="item.href"
            :aria-current="props['aria-current']"
            target="_blank"
            rel="noreferrer"
            @click="props.onClick"
            >{{ item.label }}</a
          >
          <NuxtLink
            v-else
            :to="item.href ?? '/'"
            :class="props.class"
            :aria-current="props['aria-current']"
            @click="props.onClick"
            >{{ item.label }}</NuxtLink
          >
        </template>
      </Navigation>

      <div
        class="lang-switch"
        :aria-label="t('nav.language')"
      >
        <ScrollSelect
          v-model="language"
          :label="t('nav.language')"
          :options="localeOptions"
          :pending="pendingLocale"
          hide-label
        />
      </div>
    </div>
  </header>
</template>
