<script setup lang="ts">
import { useI18n } from '@/i18n'

const { t } = useI18n()
const steps = ['join', 'choose', 'connect'] as const
const officialLinks = [
  { label: 'privacyLink', href: 'https://www.pcpd.org.hk/english/data_privacy_law/6_data_protection_principles/principles.html' },
  { label: 'licensingLink', href: 'https://www.coms-auth.hk/en/licensing/telecommunications/sbo/index.html' },
] as const
</script>

<template>
  <section class="landing-guide" aria-labelledby="landing-guide-title">
    <h2 id="landing-guide-title">{{ t('browser.landing.guide') }}</h2>
    <ol class="landing-steps">
      <li v-for="step in steps" :key="step">
        <h3>{{ t(`browser.landing.${step}`) }}</h3>
        <p>{{ t(`browser.landing.${step}Hint`) }}</p>
      </li>
    </ol>
  </section>
  <section class="landing-guide landing-operations" aria-labelledby="landing-operations-title">
    <h2 id="landing-operations-title">{{ t('browser.landing.operations') }}</h2>
    <div>
      <p>{{ t('browser.landing.operators') }}</p>
      <p>{{ t('browser.landing.privacy') }}</p>
      <ul class="landing-sources">
        <li v-for="link in officialLinks" :key="link.label">
          <a :href="link.href">{{ t(`browser.landing.${link.label}`) }}</a>
        </li>
      </ul>
    </div>
  </section>
</template>
