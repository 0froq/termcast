<script setup lang="ts">
import { useHead } from '#imports'
import { useI18n } from 'vue-i18n'
import CopyButton from '../components/CopyButton.vue'
import { useSiteLink } from '../composables/useSiteLink'

const { t } = useI18n()
const link = useSiteLink()
const installCommand = 'go install github.com/0froq/termcast/cmd/termcast@latest'

useHead(() => ({ title: t('site.title') }))
</script>

<template>
  <div class="landing">
    <section class="hero section">
      <div class="hero-copy">
        <p class="eyebrow">
          {{ t('home.kicker') }}
        </p>
        <h1 class="hero-title">
          {{ t('home.title') }}
        </h1>
        <p class="hero-lede">
          {{ t('home.lede') }}
        </p>

        <div class="install-block">
          <span class="install-label">{{ t('home.installLabel') }}</span>
          <div class="install-row">
            <code class="install-command">{{ installCommand }}</code>
            <CopyButton :text="installCommand" />
          </div>
        </div>

        <div class="hero-actions">
          <NuxtLink
            class="button button-primary"
            :to="link('/docs/usage')"
            >{{ t('home.docs') }} →</NuxtLink
          >
          <NuxtLink
            class="button button-ghost"
            :to="link('/docs/recipes')"
            >{{ t('home.recipes') }}</NuxtLink
          >
        </div>
      </div>

      <div class="hero-visual">
        <div class="terminal-frame">
          <div class="terminal-bar">
            <span class="terminal-dots"> <i /><i /><i /> </span>
            <span class="terminal-title">{{ t('home.terminalTitle') }}</span>
            <span class="terminal-meta">118 × 34</span>
          </div>
          <img
            :src="'/screens/01-overview.png'"
            :alt="t('home.screenshotAlt')"
            width="1184"
            height="858"
          />
        </div>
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
        <article class="feature-card">
          <span class="feature-tag">APP</span>
          <h3>{{ t('home.features.apps.title') }}</h3>
          <p>{{ t('home.features.apps.body') }}</p>
        </article>
        <article class="feature-card">
          <span class="feature-tag">CLIP</span>
          <h3>{{ t('home.features.clipboard.title') }}</h3>
          <p>{{ t('home.features.clipboard.body') }}</p>
        </article>
        <article class="feature-card">
          <span class="feature-tag">CALC</span>
          <h3>{{ t('home.features.convert.title') }}</h3>
          <p>{{ t('home.features.convert.body') }}</p>
        </article>
        <article class="feature-card">
          <span class="feature-tag">FIND</span>
          <h3>{{ t('home.features.find.title') }}</h3>
          <p>{{ t('home.features.find.body') }}</p>
        </article>
        <article class="feature-card">
          <span class="feature-tag">RUN</span>
          <h3>{{ t('home.features.automate.title') }}</h3>
          <p>{{ t('home.features.automate.body') }}</p>
        </article>
        <article class="feature-card">
          <span class="feature-tag">WEB</span>
          <h3>{{ t('home.features.web.title') }}</h3>
          <p>{{ t('home.features.web.body') }}</p>
        </article>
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
      <div class="code-card">
        <div class="code-card-bar">
          <span>shell</span>
          <span>127.0.0.1</span>
        </div>
        <pre><code><span class="prompt">$</span> termcast web
<span class="prompt">›</span> termcast web: http://127.0.0.1:63249/?token=…
<span class="comment">Press Ctrl+C to stop.</span></code></pre>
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
        <figure class="gallery-item gallery-wide">
          <div class="terminal-frame terminal-frame-small">
            <img
              :src="'/screens/08-clipboard.png'"
              :alt="t('home.gallery.clipboardAlt')"
              width="1184"
              height="858"
            />
          </div>
          <figcaption>{{ t('home.gallery.clipboardCaption') }}</figcaption>
        </figure>
        <figure class="gallery-item">
          <div class="terminal-frame terminal-frame-small">
            <img
              :src="'/screens/03-system.png'"
              :alt="t('home.gallery.systemAlt')"
              width="1184"
              height="858"
            />
          </div>
          <figcaption>{{ t('home.gallery.systemCaption') }}</figcaption>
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
          <h3>{{ t('home.docsUsage.title') }}</h3>
          <p>{{ t('home.docsUsage.body') }}</p>
          <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
        </NuxtLink>
        <NuxtLink
          class="docs-card"
          :to="link('/docs/recipes')"
        >
          <h3>{{ t('home.docsRecipes.title') }}</h3>
          <p>{{ t('home.docsRecipes.body') }}</p>
          <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
        </NuxtLink>
        <NuxtLink
          class="docs-card"
          :to="link('/docs/changelog')"
        >
          <h3>{{ t('home.docsChangelog.title') }}</h3>
          <p>{{ t('home.docsChangelog.body') }}</p>
          <span class="docs-card-cta">{{ t('home.docsCta') }} →</span>
        </NuxtLink>
      </div>
    </section>
  </div>
</template>
