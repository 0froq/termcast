<script setup lang="ts">
import { Badge, Card, CodeBlock, CopyButton } from '@froq/ui'
import { useHead } from '#imports'
import { useI18n } from 'vue-i18n'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()
const installCommand = 'go install github.com/0froq/termcast/cmd/termcast@latest'
const webCommand = 'termcast web'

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
          >
            <template #action>
              <CopyButton
                :text="installCommand"
                :label="t('home.copy')"
                :copied-label="t('home.copied')"
                :error-label="t('home.copyFailed')"
              />
            </template>
          </CodeBlock>
        </div>

        <div class="hero-actions">
          <NuxtLink
            class="ui-button hero-cta"
            :to="link('/docs/usage')"
            >{{ t('home.docs') }} <span aria-hidden="true">→</span></NuxtLink
          >
          <NuxtLink
            class="ui-button hero-cta is-quiet"
            :to="link('/docs/recipes')"
            >{{ t('home.recipes') }}</NuxtLink
          >
        </div>
      </div>

      <figure class="hero-visual">
        <div class="terminal-frame">
          <img
            :src="'/screens/08-clipboard.png'"
            :alt="t('home.screenshotAlt')"
            width="1184"
            height="620"
          />
        </div>
      </figure>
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
          <Badge>APP</Badge>
          <h3>{{ t('home.features.apps.title') }}</h3>
          <p>{{ t('home.features.apps.body') }}</p>
        </Card>
        <Card class="feature-card">
          <Badge>CLIP</Badge>
          <h3>{{ t('home.features.clipboard.title') }}</h3>
          <p>{{ t('home.features.clipboard.body') }}</p>
        </Card>
        <Card class="feature-card">
          <Badge>CALC</Badge>
          <h3>{{ t('home.features.convert.title') }}</h3>
          <p>{{ t('home.features.convert.body') }}</p>
        </Card>
        <Card class="feature-card">
          <Badge>FIND</Badge>
          <h3>{{ t('home.features.find.title') }}</h3>
          <p>{{ t('home.features.find.body') }}</p>
        </Card>
        <Card class="feature-card">
          <Badge>RUN</Badge>
          <h3>{{ t('home.features.automate.title') }}</h3>
          <p>{{ t('home.features.automate.body') }}</p>
        </Card>
        <Card class="feature-card">
          <Badge>WEB</Badge>
          <h3>{{ t('home.features.web.title') }}</h3>
          <p>{{ t('home.features.web.body') }}</p>
        </Card>
      </div>
    </section>

    <section class="section web-band">
      <div class="web-copy">
        <p class="eyebrow">
          {{ t('home.web.kicker') }}
        </p>
        <h2 class="section-title">
          {{ t('home.web.title') }}
        </h2>
        <p class="section-lede">
          {{ t('home.web.lede') }}
        </p>
        <p class="web-note">
          {{ t('home.web.note') }}
        </p>
      </div>
      <CodeBlock
        label="shell · 127.0.0.1"
        class="web-code"
      >
        <template #action>
          <CopyButton
            :text="webCommand"
            :label="t('home.copy')"
            :copied-label="t('home.copied')"
            :error-label="t('home.copyFailed')"
          />
        </template>
        <pre
          class="ui-code-block-pre web-code-pre"
        ><code><span class="prompt">$</span> {{ webCommand }}
<span class="prompt">›</span> termcast web: http://127.0.0.1:63249/?token=…
<span class="comment">Press Ctrl+C to stop.</span></code></pre>
      </CodeBlock>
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
          <div class="terminal-frame terminal-frame-small">
            <img
              :src="'/screens/01-overview.png'"
              :alt="t('home.gallery.overviewAlt')"
              width="1184"
              height="620"
            />
          </div>
          <figcaption>{{ t('home.gallery.overviewCaption') }}</figcaption>
        </figure>
        <figure class="gallery-item">
          <div class="terminal-frame terminal-frame-small">
            <img
              :src="'/screens/09-actions.png'"
              :alt="t('home.gallery.actionsAlt')"
              width="1184"
              height="620"
            />
          </div>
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
            <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
          </Card>
        </NuxtLink>
        <NuxtLink
          class="docs-card"
          :to="link('/docs/recipes')"
        >
          <Card class="docs-card-inner">
            <h3>{{ t('home.docsRecipes.title') }}</h3>
            <p>{{ t('home.docsRecipes.body') }}</p>
            <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
          </Card>
        </NuxtLink>
        <NuxtLink
          class="docs-card"
          :to="link('/docs/changelog')"
        >
          <Card class="docs-card-inner">
            <h3>{{ t('home.docsChangelog.title') }}</h3>
            <p>{{ t('home.docsChangelog.body') }}</p>
            <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
          </Card>
        </NuxtLink>
      </div>
    </section>
  </div>
</template>
