<script setup lang="ts">
import type { NavigationItem } from '@froq/ui'
import { Navigation } from '@froq/ui'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()

const navItems = computed<NavigationItem[]>(() => [
  { value: 'docs', label: t('nav.docs'), href: link('/docs/usage') },
  { value: 'github', label: t('footer.source'), href: 'https://github.com/0froq/termcast' },
])

const activeFooter = computed({
  get: () => '',
  set: () => {},
})
</script>

<template>
  <footer class="site-footer">
    <div class="site-footer-inner">
      <p class="footer-brand">
        <span
          class="brand-cursor"
          aria-hidden="true"
        />
        termcast
      </p>
      <p class="footer-note">{{ t('footer.note') }} {{ t('footer.built') }}</p>
      <Navigation
        v-model="activeFooter"
        class="footer-nav"
        :items="navItems"
        :aria-label="t('footer.source')"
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
    </div>
  </footer>
</template>
