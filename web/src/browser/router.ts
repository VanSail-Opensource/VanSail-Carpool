import { createRouter, createWebHistory } from 'vue-router'
import { useBrowserSession } from './session'
import { adminEntranceDestination } from './navigation'
import { installBrowserRouteRecovery } from './routeRecovery'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    { path: '/', name: 'browser-entry', component: () => import('./BrowserLanding.vue'), meta: { public: true } },
    { path: '/admin/login', redirect: to => ({ path: '/', query: to.query }) },
    { path: '/admin/access', name: 'browser-access', component: () => import('./BrowserAccess.vue'), meta: { public: true } },
    { path: '/payment-result', name: 'payment-result', component: () => import('@/views/PaymentResultView.vue'), meta: { public: true, payment: true } },
    { path: '/admin', redirect: '/admin/overview' },
    { path: '/admin/overview', name: 'admin-overview', component: () => import('./OperationsOverview.vue'), meta: { console: true, adminSection: 'overview' } },
    { path: '/admin/entitlements', redirect: '/admin/users' },
    { path: '/admin/pm', redirect: '/admin/users' },
    { path: '/admin/onboarding', redirect: '/admin/settings?settingsTab=onboarding' },
    { path: '/admin/api-access', redirect: '/admin/settings?settingsTab=api-access' },
    { path: '/admin/pricing', component: () => import('@/views/AdminPricingView.vue'), meta: { console: true, adminSection: 'pricing', pricingMode: 'overview' } },
    { path: '/admin/pricing/operations', component: () => import('@/views/AdminPricingView.vue'), meta: { console: true, adminSection: 'pricing', pricingMode: 'operations' } },
    { path: '/admin/pricing/exports', component: () => import('@/views/AdminPricingView.vue'), meta: { console: true, adminSection: 'pricing', pricingMode: 'exports' } },
    { path: '/admin/pricing/products/:productId', component: () => import('@/views/AdminPricingView.vue'), meta: { console: true, adminSection: 'pricing', pricingMode: 'product' } },
    { path: '/admin/users/:userId/pricing', component: () => import('@/views/AdminPricingView.vue'), meta: { console: true, adminSection: 'pricing', pricingMode: 'user' } },
    { path: '/admin/users/:userId', name: 'admin-user', component: () => import('@/views/AdminUserView.vue'), meta: { console: true, adminSection: 'users' } },
    { path: '/admin/ip-lookup', name: 'admin-ip-lookup', component: () => import('@/views/AdminIPLookupView.vue'), meta: { console: true, adminSection: 'ip-lookup' } },
    { path: '/admin/:section(settings|statistics|xnode|usdt|catalog|hourly|activity|affiliates|coupons|users|backups|database|audit)', name: 'admin', component: () => import('@/views/AdminView.vue'), meta: { console: true } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async to => {
  if (to.name === 'browser-access' || to.meta.payment) return true
  const session = useBrowserSession()
  await session.bootstrap()
  // Keep initial transport failures recoverable without redirecting away from the requested URL.
  if (session.error && !session.state) return false
  if (to.meta.console && !session.isAdmin) return { path: '/', query: { returnTo: to.fullPath } }
  if (to.name === 'browser-entry' && session.isAdmin) return adminEntranceDestination(router, to.query.returnTo)
  return true
})
export const browserRouteRecovery = installBrowserRouteRecovery(router)
export default router
