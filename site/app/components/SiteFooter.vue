<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()

const docsLink = computed(() => link('/docs/usage'))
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
      <nav
        class="footer-nav"
        :aria-label="t('footer.source')"
      >
        <NuxtLink :to="docsLink">{{ t('nav.docs') }}</NuxtLink>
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
