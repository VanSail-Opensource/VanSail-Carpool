import { createRouter } from 'vue-router'

import { useSessionStore } from '@/stores/session'
import { getTelegramStartParam, isTelegramWebAppDetected } from '@/utils/telegram'
import { hideTelegramKeyboard } from '@/utils/telegramCapabilities'
import ActivityView from '@/views/ActivityView.vue'
import CatalogView from '@/views/CatalogView.vue'
import HomeView from '@/views/HomeView.vue'
import SettingsView from '@/views/SettingsView.vue'
import { resolveProtectedRoute } from './guards'
import { createAppHistory } from './history'
import { installMemberRouteRecovery } from './memberRouteRecovery'
import { memberViews } from './memberViews'

export function createMemberRouter(hostReady?: Promise<unknown>) {
  const router = createRouter({
    // The member entry already classified this launch before requesting the SDK.
    history: createAppHistory(hostReady ? true : undefined),
    scrollBehavior: () => ({ top: 0 }),
    routes: [
      { path: '/', name: 'root', component: () => import('@/views/EntryView.vue') },
      {
        path: '/onboarding',
        name: 'onboarding',
        component: () => import('@/views/OnboardingView.vue'),
        meta: { immersive: true },
      },
      // These views open dialogs from a query and then consume it in place.
      { path: '/home', name: 'home', component: HomeView, meta: { actionQuery: true } },
      { path: '/subscription', name: 'subscription', component: memberViews['/subscription'], meta: { actionQuery: true } },
      { path: '/settings', name: 'settings', component: SettingsView, meta: { actionQuery: true } },
      { path: '/settings/diy', redirect: '/advanced/diy' },
      { path: '/abuse-logs', name: 'abuse-logs', component: memberViews['/abuse-logs'] },
      { path: '/advanced', name: 'advanced', component: memberViews['/advanced'] },
      { path: '/advanced/diy', name: 'diy', component: memberViews['/advanced/diy'] },
      { path: '/advanced/fingerprint', name: 'advanced-fingerprint', component: memberViews['/advanced/fingerprint'] },
      { path: '/advanced/eim-nat', name: 'advanced-eim-nat', component: memberViews['/advanced/eim-nat'] },
      { path: '/advanced/abuse-score', name: 'advanced-abuse-score', component: memberViews['/advanced/abuse-score'] },
      { path: '/settings/admin-access', name: 'admin-access', component: () => import('@/components/settings/AdminAccessPanel.vue') },
      { path: '/connections', name: 'connections', component: memberViews['/connections'] },
      { path: '/catalog', name: 'catalog', component: CatalogView },
      { path: '/ai-assisted-control', name: 'ai-assisted-control', component: memberViews['/ai-assisted-control'] },
      { path: '/knowledgebase', redirect: { name: 'ai-assisted-control' } },
      { path: '/payment-result', name: 'payment-result', component: () => import('@/views/PaymentResultView.vue'), meta: { immersive: true, browserPublic: true } },
      { path: '/balance', redirect: { name: 'home', query: { topUp: '1' } } },
      { path: '/activity', name: 'activity', component: ActivityView },
      { path: '/games', redirect: '/activity' },
      { path: '/affiliates', name: 'affiliates', component: memberViews['/affiliates'] },
      { path: '/community', name: 'community', component: memberViews['/community'] },
      { path: '/ip-lookup', name: 'ip-lookup', component: () => import('@/views/IPLookupView.vue') },
      { path: '/admin/:pathMatch(.*)*', redirect: to => ({ name: 'admin-access', query: { returnTo: to.fullPath } }) },
      { path: '/:pathMatch(.*)*', redirect: '/' },
    ],
  })

  let telegramStartParamConsumed = false
  const memberRecovery = installMemberRouteRecovery(router)

  router.beforeEach(async (to) => {
    const store = useSessionStore()
    if (!hostReady && to.meta.browserPublic === true && !isTelegramWebAppDetected()) return true
    // The initial shell can mount before the SDK; navigation must still wait
    // for host initialization and the verified store before resolving a view.
    if (hostReady) {
      try { await hostReady } catch { return false }
    }
    if (store.status !== 'error') await store.bootstrap()
    if (!store.isAuthenticated) return false
    if (!telegramStartParamConsumed && to.name === 'root' && store.user) {
      telegramStartParamConsumed = true
      const match = /^admin_user_([A-Za-z0-9_-]{1,64})$/.exec(getTelegramStartParam() ?? '')
      if (match && store.isAdmin) return { name: 'admin-access', query: { returnTo: `/admin/users/${match[1]}` } }
    }
    const protectedRedirect = resolveProtectedRoute(to, store.user)
    if (protectedRedirect) return protectedRedirect
    return true
  })

  router.afterEach(() => {
    hideTelegramKeyboard()
  })

  return Object.assign(router, { memberRecovery })
}
