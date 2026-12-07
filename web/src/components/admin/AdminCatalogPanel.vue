<script setup lang="ts">
import { computed, reactive, shallowRef } from 'vue'

import { featuresApi, type AdminStatistics, type StatisticsQuery } from '@/api/features'
import type { Combo, SquadProduct, SquadProductWrite } from '@/api/types'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import SquadProfileSummary from '@/components/squad-profile/SquadProfileSummary.vue'
import { useAdminSection } from '@/composables/useAdminSection'
import { useI18n } from '@/i18n'
import { formatBytes, formatMoney, txbInputFromMinor } from '@/utils/format'
import AdminCatalogEditor from './AdminCatalogEditor.vue'
import AdminSectionState from './AdminSectionState.vue'
import AdminSquadEditor from './AdminSquadEditor.vue'
import AdminStatisticsPanel from './AdminStatisticsPanel.vue'

const combos = useAdminSection<Combo>('combos')
const squads = useAdminSection<SquadProduct>('squad-products')
const editing = shallowRef<Combo | null | undefined>(undefined)
const deleting = shallowRef<Combo | null>(null)
const editingSquad = shallowRef<SquadProduct | null>(null)
const statisticsTarget = shallowRef<{ kind: 'combo' | 'squad'; id: string; title: string } | null>(null)
const { t } = useI18n()
type CatalogTab = 'combos' | 'squads'
const activeTab = shallowRef<CatalogTab>('combos')
const filters = reactive({ combos: { query: '', state: 'all' }, squads: { query: '', state: 'all' } })
const selected = computed(() => filters[activeTab.value])
const stateOptions = computed(() => {
  const choices = activeTab.value === 'combos'
    ? ['all', 'available', 'paused'] : ['all', 'normal', 'hidden', 'unavailable', 'missing']
  return choices.map(value => ({
    value,
    label: value === 'all' ? t('adminCatalog.allStates') :
      t(activeTab.value === 'combos' ? `adminCatalog.${value}` : `pricing.catalogStates.${value}`),
  }))
})
function matches(filter: { query: string; state: string }, state: string, ...fields: string[]): boolean {
  const query = filter.query.trim().toLocaleLowerCase()
  return (!query || fields.some(value => value.toLocaleLowerCase().includes(query))) &&
    (filter.state === 'all' || filter.state === state)
}
const visibleCombos = computed(() => combos.items.value.filter(item =>
  matches(filters.combos, item.active ? 'available' : 'paused', item.name, item.id)))
const visibleSquads = computed(() => squads.items.value.filter(item =>
  matches(filters.squads, squadState(item), item.name, item.groupId, item.id)))
const filtered = computed(() => Boolean(selected.value.query.trim() || selected.value.state !== 'all'))
function clearFilters(): void {
  selected.value.query = ''
  selected.value.state = 'all'
}
const tabs = computed(() => [{ value: 'combos', label: t('adminCatalog.plans') }, { value: 'squads', label: t('adminCatalog.squads') }])
function squadState(squad: SquadProduct): string {
 if (!squad.upstreamPresent) return 'missing'
 if (!squad.visible) return 'hidden'
 if (squad.billingMode === 'payg' && squad.paygState && squad.paygState !== 'normal') return 'unavailable'
 if (squad.billingMode !== 'payg' && squad.stockRemaining === 0) return 'unavailable'
 return 'normal'
}
const columns = computed(() => [{ id: 'name', header: t('adminWorkspace.name') }, { id: 'terms', header: t('adminWorkspace.details') }, { id: 'price', header: t('adminWorkspace.price'), meta: { class: { th: 'text-end', td: 'text-end' } } }, { id: 'status', header: t('adminWorkspace.status') }, { id: 'actions', header: t('adminWorkspace.actions'), meta: { class: { th: 'text-end', td: 'text-end' } } }])

function loadStatistics(query: StatisticsQuery): Promise<AdminStatistics> {
  const target = statisticsTarget.value
  if (!target) return Promise.reject(new Error(t('adminCatalog.chooseRecord')))
  return target.kind === 'combo'
    ? featuresApi.getAdminComboStatistics(target.id, query)
    : featuresApi.getAdminSquadStatistics(target.id, query)
}

async function save(payload: Record<string, unknown>): Promise<void> {
  if (editing.value === undefined || combos.busy.value || combos.loading.value) return
  const success = editing.value?.id
    ? await combos.update(editing.value.id, payload)
    : await combos.create(payload)
  if (success) editing.value = undefined
}

async function remove(): Promise<void> {
  if (!deleting.value || combos.busy.value || combos.loading.value) return
  const success = await combos.remove(deleting.value.id)
  if (success) deleting.value = null
}

function importSquads(): void {
  void squads.perform(() => import('@/api/client').then(({ api }) => api.importAdminSquadProducts()))
}

async function saveSquad(payload: SquadProductWrite): Promise<void> {
  if (!editingSquad.value || squads.busy.value || squads.loading.value) return
  const id = editingSquad.value.id
  const success = await squads.perform(() => import('@/api/client').then(({ api }) => api.updateAdminSquadProduct(id, payload)))
  if (success) editingSquad.value = null
}

function editCombo(combo: Combo | null): void {
  if (!combos.busy.value && !combos.loading.value) editing.value = combo
}
function hideCombo(combo: Combo): void {
  if (!combos.busy.value && !combos.loading.value) deleting.value = combo
}
function editSquad(squad: SquadProduct): void {
  if (!squads.busy.value && !squads.loading.value) editingSquad.value = squad
}
</script>

<template>
  <section class="admin-panel">
    <div class="admin-panel__heading"><div><h2>{{ t('adminCatalog.title') }}</h2><p>{{ t('adminCatalog.copy') }}</p></div><div class="row-actions"><UButton v-if="activeTab === 'combos'" icon="i-ph-plus" :label="t('adminCatalog.newCombo')" :disabled="combos.busy.value || combos.loading.value" @click="editCombo(null)" /><UButton v-else color="neutral" variant="outline" icon="i-ph-arrow-clockwise" :loading="squads.busy.value" :disabled="squads.busy.value" :label="t('adminCatalog.refreshSquads')" @click="importSquads" /></div></div>
    <UTabs v-model="activeTab" :items="tabs" variant="link" :content="false" class="admin-workspace-tabs" />
    <div class="catalog-filters">
      <UInput v-model="selected.query" type="search" icon="i-ph-magnifying-glass" :placeholder="t('adminCatalog.findRecord')" :aria-label="t('adminCatalog.findRecord')" />
      <USelect v-model="selected.state" :items="stateOptions" :aria-label="t('adminWorkspace.status')" />
      <UButton v-if="filtered" variant="link" color="neutral" :label="t('adminCatalog.clearFilters')" @click="clearFilters" />
    </div>
    <div v-show="activeTab === 'combos'">
      <AdminSectionState :loading="combos.loading.value" :error="combos.error.value" @retry="combos.load()">
        <UTable class="admin-table" role="region" tabindex="0" :aria-label="t('adminCatalog.title')" :caption="t('adminCatalog.title')" :data="visibleCombos" :columns="columns">
          <template #name-cell="{ row }"><strong>{{ row.original.name }}</strong></template>
          <template #terms-cell="{ row }"><div class="admin-cell"><span>{{ t('adminCatalog.comboSummary', { traffic: formatBytes(row.original.trafficLimitBytes), days: row.original.validityDays }) }}</span><small>{{ t(`adminCatalogEditor.reset.${row.original.resetStrategy}`) }}</small></div></template>
          <template #price-cell="{ row }">{{ formatMoney(row.original.price) }}</template>
          <template #status-cell="{ row }"><StatusBadge :tone="row.original.active ? 'success' : 'neutral'" :label="t(row.original.active ? 'adminCatalog.available' : 'adminCatalog.paused')" /></template>
          <template #actions-cell="{ row }"><div class="admin-row-actions"><UButton color="neutral" variant="ghost" icon="i-ph-chart-bar" :aria-label="t('adminCatalog.statisticsFor', { name: row.original.name })" @click="statisticsTarget = { kind: 'combo', id: row.original.id, title: t('adminCatalog.statisticsTitle', { name: row.original.name }) }" /><UButton color="neutral" variant="ghost" icon="i-ph-pencil-simple" :aria-label="t('adminCatalog.editNamed', { name: row.original.name })" :disabled="combos.busy.value || combos.loading.value" @click="editCombo(row.original)" /><UButton color="error" variant="ghost" icon="i-ph-trash" :aria-label="t('adminCatalog.hideNamed', { name: row.original.name })" :disabled="combos.busy.value || combos.loading.value" @click="hideCombo(row.original)" /></div></template>
          <template #empty>{{ t(filtered ? 'adminCatalog.noMatches' : 'adminCatalog.noCombos') }}</template>
        </UTable>
        <UButton v-if="combos.nextCursor.value" color="neutral" variant="outline" :loading="combos.loading.value" :label="t('browser.table.loadMore')" @click="combos.loadMore" />
      </AdminSectionState>
    </div>
    <div v-show="activeTab === 'squads'">
      <AdminSectionState :loading="squads.loading.value" :error="squads.error.value" @retry="squads.load()">
        <UTable class="admin-table" role="region" tabindex="0" :aria-label="t('adminCatalog.squads')" :caption="t('adminCatalog.squads')" :data="visibleSquads" :columns="columns">
          <template #name-cell="{ row }"><div class="admin-cell"><strong>{{ row.original.name }}</strong><code>{{ row.original.groupId }}</code></div></template>
          <template #terms-cell="{ row }"><SquadProfileSummary :profile="row.original.profile" compact /></template>
          <template #price-cell="{ row }"><div class="admin-cell"><span>{{ t(row.original.billingMode === 'payg' ? 'pricing.catalogPayg' : 'pricing.catalogCombo') }}</span><strong>{{ row.original.billingMode === 'payg' ? `${txbInputFromMinor(row.original.paygPrice?.minor ?? row.original.price.minor)} TXB/GB` : formatMoney(row.original.price) }}</strong></div></template>
          <template #status-cell="{ row }"><StatusBadge :tone="squadState(row.original) === 'normal' ? 'success' : 'neutral'" :label="t(`pricing.catalogStates.${squadState(row.original)}`)" /></template>
          <template #actions-cell="{ row }"><div class="admin-row-actions"><UButton color="neutral" variant="ghost" icon="i-ph-chart-bar" :aria-label="t('adminCatalog.statisticsFor', { name: row.original.name })" @click="statisticsTarget = { kind: 'squad', id: row.original.id, title: t('adminCatalog.statisticsTitle', { name: row.original.name }) }" /><UButton color="neutral" variant="ghost" icon="i-ph-pencil-simple" :aria-label="t('adminCatalog.editNamed', { name: row.original.name })" :disabled="squads.busy.value || squads.loading.value" @click="editSquad(row.original)" /></div></template>
          <template #empty>{{ t(filtered ? 'adminCatalog.noMatches' : 'adminCatalog.noSquads') }}</template>
        </UTable>
        <UButton v-if="squads.nextCursor.value" color="neutral" variant="outline" :loading="squads.loading.value" :label="t('browser.table.loadMore')" @click="squads.loadMore" />
      </AdminSectionState>
    </div>
    <AdminCatalogEditor v-if="editing !== undefined" :combo="editing ?? undefined" :squads="squads.items.value" :busy="combos.busy.value" :error="combos.error.value" @save="save" @cancel="!combos.busy.value && (editing = undefined)" />
    <AdminSquadEditor v-if="editingSquad" :squad="editingSquad" :busy="squads.busy.value" :error="squads.error.value" @save="saveSquad" @cancel="!squads.busy.value && (editingSquad = null)" />
    <USlideover :open="statisticsTarget !== null" :title="statisticsTarget?.title" @update:open="!$event && (statisticsTarget = null)"><template #body><AdminStatisticsPanel v-if="statisticsTarget" :key="`${statisticsTarget.kind}:${statisticsTarget.id}`" :title="statisticsTarget.title" :load="loadStatistics" @close="statisticsTarget = null" /></template></USlideover>
    <ConfirmDialog :open="deleting !== null" :title="t('adminCatalog.hideTitle')" :description="t('adminCatalog.hideDescription')" :confirm-label="t('adminCatalog.hideCombo')" :busy="combos.busy.value" danger @update:open="!$event && !combos.busy.value && (deleting = null)" @confirm="remove" />
  </section>
</template>

<style scoped>
.catalog-filters { display: flex; align-items: center; flex-wrap: wrap; gap: .65rem; margin-block: 1rem; }
.catalog-filters > :first-child { flex: 1 1 14rem; max-width: 30rem; }
.catalog-filters > :nth-child(2) { min-width: 10rem; }
@media (max-width: 480px) { .catalog-filters > :first-child { flex-basis: 100%; } }
</style>
