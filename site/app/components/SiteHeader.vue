<script setup lang="ts">
import type { ChoiceOption } from '@froq/ui'
import { ScrollSelect } from '@froq/ui'
import { useRoute, useRouter, useSwitchLocalePath } from '#imports'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t, locale } = useI18n()
const link = useSiteLink()
const route = useRoute()
const router = useRouter()
const switchLocalePath = useSwitchLocalePath()

const navItems = computed(() => [
  { value: 'docs', label: t('nav.docs'), href: link('/docs/usage') },
  { value: 'changelog', label: t('nav.changelog'), href: link('/docs/changelog') },
  {
    value: 'github',
    label: t('nav.github'),
    href: 'https://github.com/0froq/termcast',
    external: true,
  },
])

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

      <nav
        class="site-nav"
        :aria-label="t('nav.menu')"
      >
        <template
          v-for="item in navItems"
          :key="item.value"
        >
          <a
            v-if="item.external"
            :href="item.href"
            target="_blank"
            rel="noreferrer"
            >{{ item.label }}</a
          >
          <NuxtLink
            v-else
            :to="item.href"
            :aria-current="route.path === item.href ? 'page' : undefined"
            >{{ item.label }}</NuxtLink
          >
        </template>
      </nav>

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
