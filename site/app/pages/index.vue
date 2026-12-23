<script setup lang="ts">
import { Badge, Card, CodeBlock } from '@froq/ui'
import { useHead } from '#imports'
import { useI18n } from 'vue-i18n'
import TermcastDemo from '../components/TermcastDemo.vue'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()
const installCommand = 'go install github.com/0froq/termcast/cmd/termcast@latest'
const quickTerminalConfig =
  'keybind = global:cmd+space=toggle_quick_terminal\ncommand = /path/to/termcast'

useHead(() => ({ title: t('site.title') }))
</script>

<template>
  <div class="landing">
    <section class="hero section">
      <div class="hero-copy">
        <div class="hero-kicker">
          <Badge tone="accent">{{ t('home.kicker') }}</Badge>
        </div>
        <h1 class="hero-title">
          {{ t('home.title') }}
        </h1>
        <p class="hero-lede">
          {{ t('home.lede') }}
        </p>

        <div class="install-block">
          <CodeBlock
            :label="t('home.installLabel')"
            :code="installCommand"
            :copy-label="t('home.copy')"
            :copied-label="t('home.copied')"
            :copy-error-label="t('home.copyFailed')"
          />
        </div>

        <div class="hero-actions">
          <NuxtLink
            class="ui-button hero-cta"
            :to="link('/docs/usage')"
            >{{ t('home.docs') }} <span aria-hidden="true">→</span></NuxtLink
          >
          <a
            class="ui-button hero-cta is-quiet"
            href="#quick-terminal"
            >{{ t('home.quickTerminalCta') }}</a
          >
        </div>
      </div>

      <div class="hero-visual">
        <TermcastDemo :label="t('home.screenshotAlt')" />
      </div>
    </section>

    <section class="section">
      <div class="section-head">
        <p class="eyebrow">Features</p>
        <h2 class="section-title">
          {{ t('home.featuresTitle') }}
        </h2>
        <p class="section-lede">
          {{ t('home.featuresLede') }}
        </p>
      </div>

      <div class="feature-grid">
        <Card class="feature-card">
          <template #header>
            <Badge>APP</Badge>
          </template>
          <h3>{{ t('home.features.apps.title') }}</h3>
          <p>{{ t('home.features.apps.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>CLIP</Badge>
          </template>
          <h3>{{ t('home.features.clipboard.title') }}</h3>
          <p>{{ t('home.features.clipboard.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>CALC</Badge>
          </template>
          <h3>{{ t('home.features.convert.title') }}</h3>
          <p>{{ t('home.features.convert.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>FIND</Badge>
          </template>
          <h3>{{ t('home.features.find.title') }}</h3>
          <p>{{ t('home.features.find.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>RUN</Badge>
          </template>
          <h3>{{ t('home.features.automate.title') }}</h3>
          <p>{{ t('home.features.automate.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>SHELL</Badge>
          </template>
          <h3>{{ t('home.features.shell.title') }}</h3>
          <p>{{ t('home.features.shell.body') }}</p>
        </Card>
        <Card class="feature-card">
          <template #header>
            <Badge>LIGHT</Badge>
          </template>
          <h3>{{ t('home.features.light.title') }}</h3>
          <p>{{ t('home.features.light.body') }}</p>
        </Card>
        <Card class="feature-card is-more">
          <template #header>
            <Badge>SOON</Badge>
          </template>
          <h3>{{ t('home.features.more.title') }}</h3>
          <p>{{ t('home.features.more.body') }}</p>
        </Card>
      </div>
    </section>

    <section
      id="quick-terminal"
      class="section setup-band"
    >
      <div class="setup-grid">
        <div class="setup-copy">
          <p class="eyebrow">
            {{ t('home.setup.kicker') }}
          </p>
          <h2 class="section-title">
            {{ t('home.setup.title') }}
          </h2>
          <p class="section-lede">
            {{ t('home.setup.body') }}
          </p>
          <ol class="setup-steps">
            <li>{{ t('home.setup.step1') }}</li>
            <li>{{ t('home.setup.step2') }}</li>
            <li>{{ t('home.setup.step3') }}</li>
          </ol>
        </div>
        <div class="install-block setup-code">
          <CodeBlock
            :label="t('home.setup.exampleLabel')"
            :code="quickTerminalConfig"
          />
        </div>
      </div>
    </section>

    <section class="section">
      <div class="section-head">
        <p class="eyebrow">
          {{ t('home.gallery.kicker') }}
        </p>
        <h2 class="section-title">
          {{ t('home.gallery.title') }}
        </h2>
      </div>
      <div class="gallery">
        <figure class="gallery-item">
          <Card class="gallery-card">
            <img
              :src="'/screens/01-overview.png'"
              :alt="t('home.gallery.overviewAlt')"
              width="1122"
              height="660"
            />
          </Card>
          <figcaption>{{ t('home.gallery.overviewCaption') }}</figcaption>
        </figure>
        <figure class="gallery-item">
          <Card class="gallery-card">
            <img
              :src="'/screens/09-actions.png'"
              :alt="t('home.gallery.actionsAlt')"
              width="1122"
              height="660"
            />
          </Card>
          <figcaption>{{ t('home.gallery.actionsCaption') }}</figcaption>
        </figure>
      </div>
    </section>

    <section class="section docs-band">
      <div class="section-head">
        <p class="eyebrow">
          {{ t('home.docsKicker') }}
        </p>
        <h2 class="section-title">
          {{ t('home.docsTitle') }}
        </h2>
      </div>
      <div class="docs-cards">
        <NuxtLink
          class="docs-card"
          :to="link('/docs/usage')"
        >
          <Card class="docs-card-inner">
            <h3>{{ t('home.docsUsage.title') }}</h3>
            <p>{{ t('home.docsUsage.body') }}</p>
            <template #footer>
              <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
            </template>
          </Card>
        </NuxtLink>
        <NuxtLink
          class="docs-card"
          :to="link('/docs/changelog')"
        >
          <Card class="docs-card-inner">
            <h3>{{ t('home.docsChangelog.title') }}</h3>
            <p>{{ t('home.docsChangelog.body') }}</p>
            <template #footer>
              <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
            </template>
          </Card>
        </NuxtLink>
      </div>
    </section>
  </div>
</template>
