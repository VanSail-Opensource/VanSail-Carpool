<script setup lang="ts">
import type { Component } from 'vue'
import { computed, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import AdminSettingsPanel from '@/components/admin/AdminSettingsPanel.vue'

const route = useRoute()
const router = useRouter()
const workspace = computed({
  get: () => route.query.settingsTab === 'payments' || route.query.settingsTab === 'activity' ? route.query.settingsTab : 'runtime',
  set: (value: string) => { void router.replace({ query: { ...route.query, settingsTab: value === 'runtime' ? undefined : value } }) },
})
const category = computed({
  get: () => typeof route.query.category === 'string' ? route.query.category : '',
  set: (value: string) => { void router.replace({ query: { ...route.query, category: value || undefined } }) },
})
const backupWorkspace = computed({
  get: () => route.query.backupsTab === 'jobs' || route.query.backupsTab === 'tools' ? route.query.backupsTab : 'backups',
  set: (value: string) => { void router.replace({ query: { ...route.query, backupsTab: value === 'backups' ? undefined : value } }) },
})
const jobStatus = computed({
  get: () => route.query.jobStatus === 'failed' ? 'failed' : 'all',
  set: (value: string) => { void router.replace({ query: { ...route.query, jobStatus: value === 'failed' ? value : undefined } }) },
})
const panels: Record<string, Component> = {
  statistics: defineAsyncComponent(() => import('@/components/statistics/StatisticsPage.vue')),
  'api-access': defineAsyncComponent(() => import('@/components/admin/api-access/AdminAPITokens.vue')),
  xnode: defineAsyncComponent(() => import('@/components/admin/xnode/XNodeWorkspace.vue')),
  usdt: defineAsyncComponent(() => import('@/components/admin/usdt/AdminUSDTPage.vue')),
  catalog: defineAsyncComponent(() => import('@/components/admin/AdminCatalogPanel.vue')),
  hourly: defineAsyncComponent(() => import('@/components/admin/hourly/HourlyAdminPage.vue')),
  activity: defineAsyncComponent(() => import('@/components/admin/AdminActivityPanel.vue')),
  affiliates: defineAsyncComponent(() => import('@/components/admin/affiliates/AdminAffiliatesPanel.vue')),
  coupons: defineAsyncComponent(() => import('@/components/admin/AdminCouponsPanel.vue')),
  onboarding: defineAsyncComponent(() => import('@/components/admin/AdminOnboardingPanel.vue')),
  users: defineAsyncComponent(() => import('@/components/admin/AdminUsersPanel.vue')),
  backups: defineAsyncComponent(() => import('@/components/admin/AdminBackupsPanel.vue')),
  database: defineAsyncComponent(() => import('@/components/admin/AdminDatabasePanel.vue')),
  audit: defineAsyncComponent(() => import('@/components/admin/AdminAuditPanel.vue')),
}
const panel = computed(() => panels[String(route.params.section)] ?? AdminSettingsPanel)
</script>

<template>
  <AdminSettingsPanel v-if="route.params.section === 'settings'" v-model:workspace="workspace" v-model:category="category" />
  <component :is="panels.backups" v-else-if="route.params.section === 'backups'" v-model:workspace="backupWorkspace" v-model:job-status="jobStatus" />
  <component v-else :is="panel" :key="String(route.params.section)" />
</template>
