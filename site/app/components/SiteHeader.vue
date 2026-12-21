<script setup lang="ts">
import { useSwitchLocalePath } from '#imports'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t, locale } = useI18n()
const link = useSiteLink()
const switchLocalePath = useSwitchLocalePath()
</script>

<template>
  <header class="site-header">
    <div class="site-header-inner">
      <NuxtLink
        class="brand"
        :to="link('/')"
        :aria-label="t('site.title')"
      >
        <span class="brand-cursor">▌</span>
        <span>termcast</span>
      </NuxtLink>

      <nav
        class="site-nav"
        :aria-label="t('nav.menu')"
      >
        <NuxtLink :to="link('/docs/usage')">{{ t('nav.docs') }}</NuxtLink>
        <NuxtLink :to="link('/docs/recipes')">{{ t('nav.recipes') }}</NuxtLink>
        <NuxtLink :to="link('/docs/changelog')">{{ t('nav.changelog') }}</NuxtLink>
        <a
          href="https://github.com/0froq/termcast"
          target="_blank"
          rel="noreferrer"
          >{{ t('nav.github') }}</a
        >
      </nav>

      <div
        class="lang-switch"
        :aria-label="t('nav.language')"
      >
        <NuxtLink
          v-if="locale !== 'en'"
          :to="switchLocalePath('en')"
          lang="en"
          >EN</NuxtLink
        >
        <span
          v-else
          class="is-active"
          aria-current="true"
          >EN</span
        >
        <span class="lang-sep">/</span>
        <NuxtLink
          v-if="locale !== 'zh'"
          :to="switchLocalePath('zh')"
          lang="zh-CN"
          >中文</NuxtLink
        >
        <span
          v-else
          class="is-active"
          aria-current="true"
          >中文</span
        >
      </div>
    </div>
  </header>
</template>
