<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { AnimatePresence, motion } from 'motion-v'

import { useIPLookupAvailability } from '@/composables/useIPLookupAvailability'
import { useCommunityAccess } from '@/composables/useCommunityAccess'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { motionDurations } from '@/composables/motionPresets'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { focusWithoutScrolling } from '@/utils/dom'
import { isTelegramWebAppDetected, telegramFullscreenState } from '@/utils/telegram'
import { usePreferencesStore } from '@/stores/preferences'
import { useTelegramSettingsButton } from '@/composables/useTelegramSettingsButton'
import MobileNavigation from './MobileNavigation.vue'
import SettingsNavigationRow from '@/components/settings/SettingsNavigationRow.vue'
import { desktopNavigationItems } from './navigation'
import { usePageTransition } from './usePageTransition'
import { useNavigationExpansion } from './useNavigationExpansion'

const props = withDefaults(defineProps<{ authorized?: boolean }>(), { authorized: true })
const authorized = () => props.authorized

const route = useRoute()
const router = useRouter()
const sessionStore = useSessionStore()
const preferences = usePreferencesStore()
const { t } = useI18n()
const { activeCombo: hasValidCombo, hasAccess, loading: accessLoading, refresh: refreshCommunityAccess } = useCommunityAccess(authorized)

// New users keep Home and Explore as primary tabs with Knowledgebase always
// available; their language and currency controls move onto Home until they
// hold a fixed-term combo, a positive balance or administrator rights.
// Wait for the access read so paying members never lose Settings for one
// request window; a new user's navigation settles as soon as access is known.
const isNewUser = computed(() => !sessionStore.isAdmin && !accessLoading.value && !hasAccess.value)
useTelegramSettingsButton(() => { void router.push('/settings') }, () => authorized() && !isNewUser.value)

const { enabled: ipLookupEnabled, refresh: refreshIPLookupAvailability } = useIPLookupAvailability(authorized)
const showActivity = computed(() => hasValidCombo.value && preferences.showActivity)
const desktopItems = computed(() => desktopNavigationItems(t, sessionStore.isAdmin, hasValidCombo.value && preferences.showAroundTX, showActivity.value, ipLookupEnabled.value, hasAccess.value, isNewUser.value))
const expandedNavigation = useNavigationExpansion(() => desktopItems.value)
const transition = usePageTransition(router, () => desktopItems.value)
const { reducedMotion, offset } = useMotionPreferences()
const showBackButton = computed(() => authorized() && !['/', '/home'].includes(route.path))
const appContent = useTemplateRef<globalThis.HTMLDivElement>('appContent')
const mainContent = useTemplateRef<globalThis.HTMLElement>('mainContent')
const isFullscreen = telegramFullscreenState()
const pageMotion = computed(() => {
  const distance = offset(14)
  const axis = transition.wide.value ? 'y' : 'x'
  const direction = transition.direction.value === 'backward' ? -1 : 1
  const enter = { opacity: reducedMotion.value ? 0 : 0.75, [axis]: direction * distance }
  const exit = { opacity: 0, [axis]: direction * -distance }
  return {
    initial: reducedMotion.value ? { opacity: 1, x: 0, y: 0 } : enter,
    animate: { opacity: 1, [axis]: 0 },
    exit: reducedMotion.value ? { opacity: 1 } : exit,
    transition: { duration: reducedMotion.value ? 0 : motionDurations.normal, ease: [0.23, 1, 0.32, 1] as [number, number, number, number] },
  }
})

function resolveDashboardPersistence(): boolean {
  if (isTelegramWebAppDetected()) return false

  try {
    const storage = globalThis.localStorage
    const probeKey = '__txc_dashboard_storage_probe__'
    storage.setItem(probeKey, '1')
    storage.removeItem(probeKey)
    return true
  } catch {
    return false
  }
}

const dashboardPersistent = resolveDashboardPersistence()

function goBack(): void {
  try {
    void Promise.resolve(router.back()).catch(() => undefined)
  } catch {
    // The router may already be disposing the current view.
  }
}

useTelegramBackButton(showBackButton, goBack)

watch(() => [route.path, authorized()] as const, ([path, allowed], [previousPath, previousAllowed]) => {
  if (!allowed || !previousAllowed || path === previousPath) return
  void refreshCommunityAccess()
  void refreshIPLookupAvailability()
  void preferences.refresh()
  void nextTick()
    .then(() => {
      if (appContent.value) {
        appContent.value.scrollTop = 0
        appContent.value.scrollLeft = 0
      }
      if (mainContent.value) focusWithoutScrolling(mainContent.value)
    })
    .catch(() => undefined)
})
</script>

<template>
  <div class="app-frame" :class="{ 'app-frame--fullscreen': isFullscreen }">
    <a v-if="authorized()" class="member-skip" href="#main-content" @click.prevent="mainContent?.focus()">{{ t('nav.skip') }}</a>
    <UDashboardGroup class="app-dashboard" storage="local" :persistent="dashboardPersistent" storage-key="tx-carpool-shell" unit="rem">
      <UDashboardSidebar v-if="authorized()" id="navigation-compact" class="side-rail app-dashboard__sidebar" :default-size="14" :min-size="14" :max-size="20" :ui="{ body: 'px-0', footer: 'px-0' }" resizable>
        <template #default>
          <nav class="side-rail__nav" :aria-label="$t('nav.primary')">
            <UNavigationMenu v-model="expandedNavigation" :items="desktopItems" type="multiple" orientation="vertical" color="primary" variant="pill" />
          </nav>
        </template>
        <template #footer>
          <footer v-if="!isNewUser" class="side-rail__footer">
            <SettingsNavigationRow icon="i-ph-sliders-horizontal-bold" :label="$t('diy.title')" path="/settings/diy" compact />
            <SettingsNavigationRow v-if="sessionStore.isAdmin" icon="i-ph-shield-check-bold" :label="$t('browser.adminAccess')" path="/settings/admin-access" compact />
          </footer>
        </template>
      </UDashboardSidebar>

      <div class="app-route-viewport">
        <main v-if="!authorized()" class="app-main">
          <slot name="pending" />
        </main>
        <AnimatePresence v-else :initial="false" mode="sync">
          <motion.div
            :key="route.path"
            ref="appContent"
            class="app-frame__content"
            :initial="pageMotion.initial"
            :animate="pageMotion.animate"
            :exit="pageMotion.exit"
            :transition="pageMotion.transition"
          >
            <main id="main-content" ref="mainContent" class="app-main" tabindex="-1">
              <slot />
            </main>
          </motion.div>
        </AnimatePresence>
      </div>
    </UDashboardGroup>

    <MobileNavigation v-if="authorized()" :is-admin="sessionStore.isAdmin" :is-new-user="isNewUser" :show-activity="showActivity" />
  </div>
</template>
