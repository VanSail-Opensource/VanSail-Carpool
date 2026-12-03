<script setup lang="ts">
import { restoreCatalogOptions } from '@/api/cache/catalogOptions'
import { computed, onMounted, onScopeDispose, shallowRef, toValue, watch } from 'vue'

import { adminOperationsApi, type AdminCatalogOptions, type OperationReceipt } from '@/api/adminOperations'
import type { AdminUserSummary } from '@/api/types'
import InlineNotice from '@/components/common/InlineNotice.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useAdminSection } from '@/composables/useAdminSection'
import { localizedError, useI18n } from '@/i18n'
import { formatDate, formatMoney } from '@/utils/format'
import AdminSectionState from './AdminSectionState.vue'
import AdminBulkExtensionDialog from './users/AdminBulkExtensionDialog.vue'
import AdminUserSearchFilters, { type AdminUserSearchFiltersValue } from './users/AdminUserSearchFilters.vue'

const { items, nextCursor, loading, error, load, loadMore } = useAdminSection<AdminUserSummary>('users')
const { t } = useI18n()
const query = shallowRef('')
const success = shallowRef<string | null>(null)
const bulkOpen = shallowRef(false)
const filterOptions = shallowRef<AdminCatalogOptions>({ combos: [], squads: [] })
const filters = shallowRef<AdminUserSearchFiltersValue>({ state: '', comboIds: [], squadUuids: [], match: 'and' })
const filterError = shallowRef<string | null>(null)
const filtersLoading = shallowRef(false)
const hasCriteria = computed(() => Boolean(query.value.trim() || filters.value.state || filters.value.comboIds.length || filters.value.squadUuids.length))
const criteriaKey = computed(() => JSON.stringify(userQuery()))
const displayedKey = shallowRef(criteriaKey.value)
const requestedKey = shallowRef(criteriaKey.value)
const lastRequestIsPage = shallowRef(false)
let searchRequest = 0
const currentResults = computed(() => requestedKey.value === criteriaKey.value && displayedKey.value === criteriaKey.value)
const currentError = computed(() => requestedKey.value === criteriaKey.value ? toValue(error) : null)
const columns = computed(() => [
  { id: 'member', header: t('adminWorkspace.member') },
  { id: 'identity', header: t('memberDirectory.accountId') },
  { id: 'balance', header: t('adminUserProfile.balance'), meta: { class: { th: 'text-end', td: 'text-end' } } },
  { id: 'status', header: t('memberDirectory.synchronization') },
  { id: 'created', header: t('adminWorkspace.created') },
])

let searchTimer: ReturnType<typeof globalThis.setTimeout> | undefined

function userQuery(): Record<string, string | number | readonly string[] | undefined> {
  return {
    search: query.value.trim() || undefined, state: filters.value.state || undefined,
    comboId: filters.value.comboIds, squadUuid: filters.value.squadUuids, match: filters.value.match, limit: 25,
  }
}

async function loadFilterOptions(): Promise<void> {
  if (filtersLoading.value) return
  filtersLoading.value = true
  restoreCatalogOptions(filterOptions)
  filterError.value = null
  try {
    filterOptions.value = await adminOperationsApi.getCatalogOptions()
  } catch (caught) {
    filterError.value = localizedError(caught, 'adminUsers.filtersFailed')
  } finally { filtersLoading.value = false }
}

onMounted(() => { void loadFilterOptions() })

watch([query, filters], ([, selected], [, previousFilters]) => {
  if (searchTimer !== undefined) globalThis.clearTimeout(searchTimer)
  if (selected !== previousFilters) void reloadUsers()
  else searchTimer = globalThis.setTimeout(() => void reloadUsers(), 250)
})

onScopeDispose(() => {
  if (searchTimer !== undefined) globalThis.clearTimeout(searchTimer)
})

async function reloadUsers(): Promise<void> {
  const key = criteriaKey.value
  const sequence = ++searchRequest
  requestedKey.value = key
  lastRequestIsPage.value = false
  await load(userQuery())
  if (sequence === searchRequest && !toValue(error)) displayedKey.value = key
}

function nextPage(): Promise<void> {
  lastRequestIsPage.value = true
  return loadMore()
}

function resetCriteria(): void {
  query.value = ''
  filters.value = { state: '', comboIds: [], squadUuids: [], match: 'and' }
}

function displayName(summary: AdminUserSummary): string {
  return [summary.user.firstName, summary.user.lastName].filter(Boolean).join(' ') || summary.user.displayName || summary.user.telegramId
}

function bulkQueued(receipt: OperationReceipt): void {
  success.value = t('adminBulkExtension.queuedNotice', { id: receipt.id })
}
</script>

<template>
  <section class="admin-panel member-directory">
    <div class="admin-panel__heading">
      <div><h2>{{ t('memberDirectory.directory') }}</h2><p>{{ t('adminUsers.copy') }}</p></div>
      <UButton color="neutral" variant="outline" icon="i-ph-calendar-plus" :label="t('adminBulkExtension.open')" @click="bulkOpen = true" />
    </div>
    <div class="directory-search">
      <UInput v-model="query" type="search" icon="i-ph-magnifying-glass" :placeholder="t('adminUsers.search')" :aria-label="t('adminUsers.search')" />
      <AdminUserSearchFilters :applied="filters" :combos="filterOptions.combos" :squads="filterOptions.squads" @apply="filters = $event" />
      <UButton v-if="hasCriteria" variant="link" color="neutral" :label="t('memberDirectory.reset')" @click="resetCriteria" />
    </div>
    <InlineNotice v-if="success" tone="success">{{ success }}</InlineNotice>
    <InlineNotice v-if="filterError" tone="warning">{{ filterError }} <UButton variant="link" :loading="filtersLoading" :label="t('common.tryAgain')" @click="loadFilterOptions" /></InlineNotice>
    <AdminSectionState :key="criteriaKey" :loading="loading || (!currentResults && !currentError)" :error="currentError" @retry="lastRequestIsPage ? nextPage() : reloadUsers()">
      <p v-if="currentResults" class="directory-count" role="status">{{ t('memberDirectory.loaded', { count: items.length }) }}</p>
      <UTable v-if="currentResults" class="admin-table" role="region" tabindex="0" :aria-label="t('adminUsers.title')" :caption="t('adminUsers.title')" :data="items" :columns="columns" :loading="loading">
        <template #member-cell="{ row }"><div class="directory-member"><UButton color="neutral" variant="link" :label="displayName(row.original)" :to="{ name: 'admin-user', params: { userId: row.original.user.id } }" /><small>{{ row.original.user.telegramUsername ? '@' + row.original.user.telegramUsername : row.original.user.telegramId }}</small></div></template>
        <template #identity-cell="{ row }"><code class="directory-id">{{ row.original.user.id }}</code></template>
        <template #balance-cell="{ row }">{{ formatMoney(row.original.balance) }}</template>
        <template #status-cell="{ row }"><StatusBadge :tone="row.original.synchronization.status === 'synchronized' ? 'success' : row.original.synchronization.status === 'failed' ? 'danger' : 'warning'" :label="t(`adminUserProfile.sync.${row.original.synchronization.status}`)" /></template>
        <template #created-cell="{ row }">{{ formatDate(row.original.createdAt) }}</template>
        <template #empty><div class="empty-inline"><h3>{{ t(hasCriteria ? 'adminUsers.none' : 'memberDirectory.emptyDirectory') }}</h3><p v-if="hasCriteria">{{ t('adminUsers.noneHint') }}</p></div></template>
      </UTable>
      <UButton v-if="nextCursor && currentResults && !currentError" class="database-load-more" color="neutral" variant="outline" icon="i-ph-arrow-down" :loading="loading" :disabled="loading" :label="t('adminUsers.loadMore')" @click="nextPage" />
    </AdminSectionState>

    <AdminBulkExtensionDialog v-model:open="bulkOpen" @queued="bulkQueued" />
  </section>
</template>
<style scoped>
.directory-search { display: flex; flex-wrap: wrap; align-items: center; gap: .55rem; padding: 1rem; background: var(--canvas-soft); border: 1px solid var(--line); border-radius: .55rem; }
.directory-search > :first-child { flex: 1 1 16rem; min-width: 0; }
.directory-search :deep(input) { width: 100%; }
.directory-count { margin-block: 1rem .55rem; font-size: .83rem; color: var(--text-muted); font-variant-numeric: tabular-nums; }
.directory-member { display: grid; justify-items: start; }
.directory-member :deep(a) { padding: 0; color: var(--accent); font-weight: 650; white-space: normal; text-align: start; }
.directory-member small { color: var(--text-muted); }
.directory-id { color: var(--text-muted); user-select: all; }
.member-directory .database-load-more { margin-block-start: .8rem; }
</style>
