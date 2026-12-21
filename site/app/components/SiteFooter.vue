<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()
</script>

<template>
  <footer class="site-footer">
    <div class="site-footer-inner">
      <p class="footer-brand"><span class="brand-cursor">▌</span> termcast</p>
      <p class="footer-note">{{ t('footer.note') }} {{ t('footer.built') }}</p>
      <nav
        class="footer-nav"
        :aria-label="t('footer.source')"
      >
        <NuxtLink :to="link('/docs/usage')">{{ t('nav.docs') }}</NuxtLink>
        <a
          href="https://github.com/0froq/termcast"
          target="_blank"
          rel="noreferrer"
          >{{ t('footer.source') }}</a
        >
      </nav>
    </div>
  </footer>
</template>
