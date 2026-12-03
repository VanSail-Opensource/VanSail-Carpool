<script setup lang="ts">
import { computed, onMounted, onUnmounted, shallowRef, watch } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import { en, zh_cn } from '@nuxt/ui/locale'

import AppShell from '@/components/layout/AppShell.vue'
import AuthGate from '@/components/session/AuthGate.vue'
import CaptchaGate from '@/components/session/CaptchaGate.vue'
import MemberSessionStatus from '@/components/session/MemberSessionStatus.vue'
import AppErrorBoundary from '@/components/session/AppErrorBoundary.vue'
import { useSessionStore } from '@/stores/session'
import { usePreferencesStore } from '@/stores/preferences'
import { useDisplayCurrency } from '@/composables/useDisplayCurrency'
import { useI18n } from '@/i18n'
import { isTelegramWebAppDetected } from '@/utils/telegram'
import type { createMemberRouter } from '@/router'
import { onboardingRequiredEvent } from '@/api/http'

const route = useRoute()
const router = useRouter() as ReturnType<typeof createMemberRouter>
const recovery = router.memberRecovery
const sessionStore = useSessionStore()
const preferences = usePreferencesStore()
const displayCurrency = useDisplayCurrency()
const immersive = computed(() => route.meta.immersive === true)
const browserPublic = computed(() => route.meta.browserPublic === true && !isTelegramWebAppDetected())
const { locale } = useI18n()
const uiLocale = computed(() => locale.value === 'zh-CN' ? zh_cn : en)
const retryingRoute = shallowRef(false)
const routeReady = computed(() => sessionStore.isAuthenticated && !retryingRoute.value && route.matched.length > 0)
const routeFailure = computed(() => sessionStore.isAuthenticated && !retryingRoute.value && Boolean(recovery?.target.value))
const captcha = computed(() => sessionStore.session?.captcha?.required ? sessionStore.session.captcha : undefined)
const activeMember = computed(() => routeReady.value && !captcha.value ? sessionStore.user?.id : undefined)
const shellRevision = shallowRef(0)
watch(() => sessionStore.user?.id, (_id, previous) => {
  if (previous) shellRevision.value++
}, { flush: 'sync' })
watch(() => sessionStore.onboardingComplete ? activeMember.value ?? null : null, id => preferences.bind(id), { immediate: true })

watch(activeMember, userID => {
  displayCurrency.hydrate(userID ? sessionStore.user?.displayCurrency : undefined)
  if (userID) void displayCurrency.refresh()
}, { immediate: true })

async function retrySession(): Promise<void> {
  const destination = router.options.history.location || '/'
  retryingRoute.value = true
  try {
    await sessionStore.bootstrap(true)
    if (sessionStore.isAuthenticated) {
      const target = router.resolve(destination)
      await router.replace({ path: target.path, query: target.query, hash: target.hash, force: true })
    }
  } finally {
    retryingRoute.value = false
  }
}

let refreshingOnboarding = false
async function refreshRequiredOnboarding(): Promise<void> {
  if (refreshingOnboarding) return
  refreshingOnboarding = true
  try {
    await sessionStore.bootstrap(true)
    if (sessionStore.user && sessionStore.user.onboardingState !== 'complete') {
      await router.replace('/onboarding')
    }
  } finally {
    refreshingOnboarding = false
  }
}
function onOnboardingRequired(): void {
  void refreshRequiredOnboarding().catch(() => {
    // The route guard will retry after the next navigation or Mini App open.
  })
}
onMounted(() => globalThis.addEventListener(onboardingRequiredEvent, onOnboardingRequired))
onUnmounted(() => globalThis.removeEventListener(onboardingRequiredEvent, onOnboardingRequired))
</script>

<template>
  <UApp :locale="uiLocale" :toaster="{ position: 'top-center' }">
    <AppErrorBoundary>
      <RouterView v-if="browserPublic" v-slot="{ Component, route: currentRoute }">
        <component :is="Component" :key="currentRoute.fullPath" />
      </RouterView>
      <AuthGate
        v-else-if="sessionStore.status === 'error'"
        :message="sessionStore.error ?? $t('auth.authenticationFailed')"
        :code="sessionStore.errorCode ?? undefined"
        @retry="retrySession"
      />
      <CaptchaGate v-else-if="captcha" :key="sessionStore.user?.id" :challenge="captcha" @verified="sessionStore.updateSession" />
      <RouterView v-else-if="routeReady && immersive && !routeFailure" v-slot="{ Component, route: currentRoute }">
        <component :is="Component" :key="`${sessionStore.user?.id ?? ''}:${currentRoute.fullPath}`" />
      </RouterView>
      <AppShell v-else :key="shellRevision" :authorized="routeReady && !immersive">
        <template #notice>
          <section v-if="routeFailure && recovery" class="member-route-notice" role="alert">
            <h2>{{ $t('recovery.routeTitle') }}</h2>
            <p>{{ $t(recovery.canReload.value ? 'recovery.routeReloadHint' : 'recovery.routeHint') }}</p>
            <div class="button-row">
              <UButton :loading="recovery.retrying.value" :label="$t('common.tryAgain')" @click="recovery.retry" />
              <UButton color="neutral" variant="outline" :label="$t('nav.home')" @click="router.push('/home').catch(() => undefined)" />
              <UButton v-if="recovery.canReload.value" color="neutral" variant="link" :label="$t('recovery.reload')" @click="recovery.reload" />
            </div>
          </section>
        </template>
        <template #pending><MemberSessionStatus v-if="!routeFailure" :authenticated="sessionStore.isAuthenticated" /></template>
        <RouterView v-slot="{ Component, route: currentRoute }">
          <component :is="Component" :key="currentRoute.meta.actionQuery ? currentRoute.path : currentRoute.fullPath" />
        </RouterView>
      </AppShell>
    </AppErrorBoundary>
  </UApp>
</template>

<style scoped>
.member-route-notice { position: sticky; top: 0; z-index: 2; padding: 1rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--canvas); }
.member-route-notice h2 { margin: 0; font-size: 1rem; }
.member-route-notice p { margin: .5rem 0 .75rem; color: var(--text-muted); }
</style>
