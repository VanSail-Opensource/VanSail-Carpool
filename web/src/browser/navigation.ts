import type { Router } from 'vue-router'

export const adminGroups = [
  { labelKey: 'browser.console', sections: [
    { value: 'overview', labelKey: 'browser.overview.title', icon: 'i-ph-squares-four-bold' },
  ] },
  { labelKey: 'adminNav.accounts', sections: [
    { value: 'users', labelKey: 'adminNav.users', icon: 'i-ph-users-bold' },
    { value: 'affiliates', labelKey: 'adminNav.affiliates', icon: 'i-ph-handshake-bold' },
    { value: 'onboarding', labelKey: 'adminNav.onboarding', icon: 'i-ph-user-plus-bold' },
  ] },
  { labelKey: 'adminNav.commerce', sections: [
    { value: 'pricing', labelKey: 'pricing.title', icon: 'i-ph-chart-line-bold' },
    { value: 'catalog', labelKey: 'adminNav.catalog', icon: 'i-ph-package-bold' },
    { value: 'hourly', labelKey: 'hourly.admin.title', icon: 'i-ph-clock-bold' },
    { value: 'coupons', labelKey: 'adminNav.coupons', icon: 'i-ph-ticket-bold' },
    { value: 'usdt', labelKey: 'adminUsdt.title', icon: 'i-ph-currency-circle-dollar-bold' },
    { value: 'activity', labelKey: 'adminNav.activity', icon: 'i-ph-game-controller-bold' },
  ] },
  { labelKey: 'browser.services', sections: [
    { value: 'statistics', labelKey: 'statistics.title', icon: 'i-ph-chart-donut-bold' },
    { value: 'xnode', labelKey: 'xnode.title', icon: 'i-ph-hard-drives-bold' },
    { value: 'ip-lookup', labelKey: 'ipLookup.adminTitle', icon: 'i-ph-globe-bold' },
  ] },
  { labelKey: 'adminNav.system', sections: [
    { value: 'settings', labelKey: 'adminNav.settings', icon: 'i-ph-gear-six-bold' },
    { value: 'api-access', labelKey: 'apiTokens.title', icon: 'i-ph-key-bold' },
    { value: 'backups', labelKey: 'adminNav.backups', icon: 'i-ph-archive-bold' },
    { value: 'database', labelKey: 'adminNav.database', icon: 'i-ph-database-bold' },
    { value: 'audit', labelKey: 'adminNav.audit', icon: 'i-ph-clock-counter-clockwise-bold' },
  ] },
] as const

export function adminEntranceDestination(router: Pick<Router, 'resolve'>, returnTo: unknown): string {
  if (typeof returnTo === 'string' && returnTo.startsWith('/admin/') && router.resolve(returnTo).meta.console) return returnTo
  return '/admin/overview'
}
