<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import BrowserPreferences from './BrowserPreferences.vue'
import { adminEntranceDestination } from './navigation'
import { useBrowserSession } from './session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useBrowserSession()
const member = computed(() => session.state?.kind === 'member' ? session.state.user : null)
const memberName = computed(() => member.value?.firstName || member.value?.telegramUsername || t('nav.member'))
const miniAppUrl = computed(() => session.config?.miniAppUrl || (session.state && 'miniAppUrl' in session.state ? session.state.miniAppUrl : ''))
const entryNotice = computed(() => session.error || (session.state && !miniAppUrl.value ? t('browser.landing.unavailable') : ''))
const services = [
  { name: 'connectivity', icon: 'i-ph-globe-bold' },
  { name: 'streaming', icon: 'i-ph-monitor-play-bold' },
  { name: 'wallet', icon: 'i-ph-wallet-bold' },
] as const

// Focus and visibility refresh can establish an admin session in an already open tab.
watch(() => session.isAdmin, isAdmin => {
  if (isAdmin && route.name === 'browser-entry') {
    void router.replace(adminEntranceDestination(router, route.query.returnTo)).catch(() => undefined)
  }
}, { immediate: true })

watch([member, miniAppUrl], ([user, url], _previous, onCleanup) => {
  if (!user || !url) return
  const timer = globalThis.setTimeout(() => globalThis.location.replace(url), 2000)
  onCleanup(() => globalThis.clearTimeout(timer))
}, { immediate: true })
</script>

<template>
  <div class="browser-landing">
    <a class="landing-skip" href="#landing-main">{{ t('nav.skip') }}</a>
    <header class="landing-masthead">
      <RouterLink class="browser-wordmark" to="/">
        <UIcon name="i-ph-intersect-square-bold" class="browser-brand-icon" aria-hidden="true" />
        <span>{{ t('app.name') }}</span>
      </RouterLink>
      <BrowserPreferences />
    </header>

    <main id="landing-main" tabindex="-1">
      <section class="landing-hero" :aria-labelledby="member ? 'member-title' : 'landing-title'">
        <div class="landing-intro">
          <template v-if="member">
            <h1 id="member-title">{{ t('browser.memberTitle', { name: memberName }) }}</h1>
            <p v-if="miniAppUrl" role="status">{{ t('browser.memberHint') }}</p>
          </template>
          <template v-else>
            <h1 id="landing-title">{{ t('browser.landing.title') }} <em>{{ t('browser.landing.titleEnd') }}</em></h1>
            <p>{{ t('browser.landing.description') }}</p>
          </template>
          <UButton
            class="landing-enter" :to="miniAppUrl || undefined" external :disabled="!miniAppUrl"
            :label="t('browser.memberEntrance')" trailing-icon="i-ph-arrow-up-right-bold"
          />
          <details v-if="!member" class="landing-admin" :open="typeof route.query.returnTo === 'string' && route.query.returnTo.startsWith('/admin')">
            <summary>
              <UIcon name="i-ph-key-bold" aria-hidden="true" />
              {{ t('browser.adminAccess') }}
              <UIcon name="i-ph-caret-down-bold" class="landing-caret" aria-hidden="true" />
            </summary>
            <p>{{ t('browser.accessInstructions') }}</p>
            <a v-if="miniAppUrl" :href="miniAppUrl">{{ t('browser.memberEntrance') }} <UIcon name="i-ph-arrow-up-right-bold" aria-hidden="true" /></a>
          </details>
          <div v-if="entryNotice" class="landing-notice">
            <p role="status">{{ entryNotice }}</p>
            <UButton color="neutral" variant="link" :label="t('common.tryAgain')" :disabled="session.loading" @click="session.bootstrap(true)" />
          </div>
        </div>
        <img class="landing-coast" src="./images/footer-connectivity.webp" alt="" width="1440" height="901" fetchpriority="high" />
      </section>

      <section v-if="!member" class="landing-guide" aria-labelledby="landing-services-title">
        <h2 id="landing-services-title">{{ t('browser.landing.services') }}</h2>
        <dl class="landing-directory">
          <div v-for="service in services" :key="service.name" class="landing-service">
            <dt><UIcon :name="service.icon" aria-hidden="true" />{{ t(`browser.landing.${service.name}`) }}</dt>
            <dd>{{ t(`browser.landing.${service.name}Hint`) }}</dd>
          </div>
        </dl>
      </section>
    </main>
  </div>
</template>
