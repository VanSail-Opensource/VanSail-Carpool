<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, shallowRef, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { localizedError, useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useBrowserSession } from './session'
import { adminGroups } from './navigation'
import BrowserPreferences from './BrowserPreferences.vue'
import ConsoleCommandPalette from './ConsoleCommandPalette.vue'
import ConsoleNavigation from './ConsoleNavigation.vue'
import { installWorkspaceMotion } from './workspaceMotion'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const identity = useSessionStore()
const session = useBrowserSession()
const drawerOpen = shallowRef(false)
const commandOpen = shallowRef(false)
const section = computed(() => String(route.params.section || route.meta.adminSection || 'overview'))
const group = computed(() => adminGroups.find(value => value.sections.some(item => item.value === section.value)))
const current = computed(() => group.value?.sections.find(item => item.value === section.value))
const sectionTitle = computed(() => t(current.value?.labelKey ?? 'browser.console'))
const detailTitle = computed(() => {
  if (route.name === 'admin-user') return t('adminUserProfile.overview')
  if (route.meta.pricingMode && route.meta.pricingMode !== 'overview') return t(`pricing.pages.${String(route.meta.pricingMode)}`)
  return ''
})
const mainContent = useTemplateRef<globalThis.HTMLElement>('mainContent')
let cleanupMotion: (() => void) | undefined
onMounted(() => { if (mainContent.value && globalThis.IntersectionObserver) cleanupMotion = installWorkspaceMotion(mainContent.value) })
onUnmounted(() => cleanupMotion?.())
watch(() => route.path, () => { void nextTick(() => {
  mainContent.value?.parentElement?.scrollTo({ top: 0, left: 0 })
  if (!mainContent.value?.closest('[aria-hidden="true"], [inert]')) mainContent.value?.focus({ preventScroll: true })
}) })
const name = computed(() => identity.user?.firstName || identity.user?.telegramUsername || t('browser.administrator'))
async function logout(): Promise<void> {
  try { await session.logout(); await router.replace('/') }
  catch (caught) { session.error = localizedError(caught, 'browser.logoutFailed') }
}
</script>

<template>
  <UDashboardGroup class="browser-console" storage="local" storage-key="txc-admin-workspace" unit="px">
    <a class="console-skip" href="#main-content" @click.prevent="mainContent?.focus()">{{ t('nav.skip') }}</a>
    <UDashboardSidebar
      id="admin-navigation" v-model:open="drawerOpen" :default-size="252" :min-size="220" :max-size="312" :collapsed-size="68" collapsible resizable
      :ui="{ root: 'console-rail', content: 'console-rail console-rail--mobile', header: 'browser-sidebar-header', body: 'browser-sidebar-body', footer: 'browser-sidebar-footer' }"
    >
      <template #header="{ collapsed }">
        <RouterLink class="browser-wordmark" to="/admin/overview" :aria-label="t('app.name')">
          <span class="browser-brand-icon"><UIcon name="i-ph-intersect-square-bold" aria-hidden="true" /></span>
          <span v-if="!collapsed">{{ t('app.name') }}<small>{{ t('browser.console') }}</small></span>
        </RouterLink>
      </template>
      <template #default="{ collapsed }">
        <ConsoleNavigation :section="section" :collapsed="collapsed" @navigate="drawerOpen = false" />
      </template>
      <template #footer="{ collapsed }">
        <div class="browser-account">
          <template v-if="!collapsed">
            <span class="browser-account__avatar" aria-hidden="true">{{ name.slice(0, 1).toUpperCase() }}</span>
            <span class="browser-account__name"><strong>{{ name }}</strong><small>{{ t('browser.administrator') }}</small></span>
          </template>
          <UButton icon="i-ph-sign-out-bold" color="neutral" variant="ghost" :aria-label="t('browser.logout')" :title="t('browser.logout')" @click="logout" />
        </div>
      </template>
    </UDashboardSidebar>
    <UDashboardPanel id="admin-workspace" :ui="{ body: 'browser-workspace' }">
      <template #header>
        <UDashboardNavbar :ui="{ root: 'browser-navbar' }">
          <template #left>
            <UDashboardSidebarCollapse />
            <div class="console-location">
              <span v-if="group" class="console-location__group">{{ t(group.labelKey) }}</span>
              <UIcon v-if="group" name="i-ph-caret-right" class="console-location__sep" aria-hidden="true" />
              <RouterLink v-if="detailTitle" :to="`/admin/${section}`">{{ sectionTitle }}</RouterLink>
              <UIcon v-if="detailTitle" name="i-ph-caret-right" class="console-location__sep" aria-hidden="true" />
              <strong>{{ detailTitle || sectionTitle }}</strong>
            </div>
          </template>
          <template #right>
            <div class="browser-navbar__tools">
              <UButton
                class="console-quick-jump"
                color="neutral"
                variant="outline"
                size="sm"
                icon="i-ph-magnifying-glass"
                :aria-label="t('browser.commandPalette.shortcutHint')"
                @click="commandOpen = true"
              >
                <span class="console-quick-jump__label">{{ t('browser.commandPalette.open') }}</span>
                <span class="console-quick-jump__kbd" aria-hidden="true"><UKbd value="meta" /><UKbd value="K" /></span>
              </UButton>
              <BrowserPreferences />
            </div>
          </template>
        </UDashboardNavbar>
      </template>
      <template #body>
        <main id="main-content" ref="mainContent" tabindex="-1" :aria-label="detailTitle || sectionTitle">
          <h1 v-if="section !== 'statistics' && section !== 'overview'" class="sr-only">{{ detailTitle || sectionTitle }}</h1>
          <UAlert v-if="session.error" color="warning" variant="soft" :title="session.error" class="mb-4" />
          <div :class="section === 'overview' ? 'console-home' : 'console-sheet'"><slot /></div>
        </main>
      </template>
    </UDashboardPanel>
    <ConsoleCommandPalette v-model:open="commandOpen" />
  </UDashboardGroup>
</template>
