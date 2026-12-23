<script setup lang="ts">
import { Banner } from '@froq/ui'
import { useI18n } from 'vue-i18n'
import SiteFooter from '../components/SiteFooter.vue'
import SiteHeader from '../components/SiteHeader.vue'

const { t } = useI18n()
</script>

<template>
  <div class="ui site">
    <Banner
      class="site-banner"
      :label="t('site.wipLabel')"
    >
      {{ t('site.wip') }}
    </Banner>
    <SiteHeader />
    <main class="site-main">
      <slot />
    </main>
    <SiteFooter />
  </div>
</template>
