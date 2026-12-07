<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { HourlySquad } from '@/api/hourly'
import type { SquadProfile } from '@/api/types'
import CatalogFilterBar, { type CatalogFilterOption, type CatalogProfileFilter } from '@/components/catalog/CatalogFilterBar.vue'
import SquadActivationDialog from '@/components/catalog/SquadActivationDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { profileTypeMeta } from '@/components/squad-profile/profile'
import { localizedError, useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'
import { txbInputFromMinor } from '@/utils/format'
import { hourlyActivationQuote, hourlyRequiredHours } from './hourlyHours'
import HourlyDisableDialog, { type HourlyDisableOriginRect } from './HourlyDisableDialog.vue'
import HourlyLegacyBlock from './HourlyLegacyBlock.vue'
import HourlyMoment from './HourlyMoment.vue'
import HourlySquadCard from './HourlySquadCard.vue'
import HourlySummary from './HourlySummary.vue'
import { useHourly } from './useHourly'

const profileOrder: readonly SquadProfile['type'][] = ['china_optimized', 'international_network', 'broadband']
const { t } = useI18n()
const hourly = useHourly()
const { value: data, loading, error, liveReady, busy, actionError } = hourly
const activeFilter = shallowRef<CatalogProfileFilter>('all')
const disabling = shallowRef<HourlySquad | null>(null)
const disableOrigin = shallowRef<HourlyDisableOriginRect | null>(null)
const activating = shallowRef<HourlySquad | null>(null)
const codeOpen = shallowRef(false)
const activationQuote = shallowRef<ReturnType<typeof hourlyActivationQuote>>(null)
interface AcquiredHourly { name: string; hours: number; price: string }
interface AccessMoment extends Partial<AcquiredHourly> { tone: 'acquired' | 'released'; name: string }
const moment = shallowRef<AccessMoment | null>(null)
const momentKey = shallowRef(0)
let pendingAcquisition: AcquiredHourly | null = null
let pendingRelease: { name: string } | null = null
const reviewedPolicyVersion = shallowRef<string | null>(null)
const consentError = shallowRef<string | null>(null)
const disableOpen = computed({ get: () => disabling.value !== null, set: value => { if (!value) { disabling.value = null; disableOrigin.value = null } } })
const enableOpen = computed({ get: () => activating.value !== null && !codeOpen.value, set: value => { if (!value) activating.value = null } })
const enableDescription = computed(() => activationQuote.value ? t('hourly.enableWarning', {
  name: activating.value?.squad.name ?? '', hours: activationQuote.value.hours,
  price: txbInputFromMinor(activationQuote.value.minor), rate: txbInputFromMinor(activationQuote.value.rateMinor),
}) : '')
const fundingSuspended = computed(() => data.value?.squads.some(item => item.enrollment?.status === 'funding_suspended') ?? false)
const filterOptions = computed<CatalogFilterOption[]>(() => {
  const list = data.value?.squads ?? []
  const present = profileOrder
    .map(type => ({
      value: type as CatalogProfileFilter,
      label: t(profileTypeMeta(type).labelKey),
      count: list.filter(item => item.squad.profile?.type === type).length,
      icon: profileTypeMeta(type).icon,
    }))
    .filter(option => option.count > 0)
  return [{ value: 'all', label: t('payg.filterAll'), count: list.length, icon: 'i-ph-squares-four' }, ...present]
})
const filteredSquads = computed(() => {
  const list = data.value?.squads ?? []
  return activeFilter.value === 'all' ? list : list.filter(item => item.squad.profile?.type === activeFilter.value)
})
function hoursFor(item: HourlySquad): number {
  return hourlyRequiredHours(item.offer, data.value?.policy.policy.activationHours ?? 0)
}
function acquisitionFor(item: HourlySquad): AcquiredHourly | null {
  const quote = hourlyActivationQuote(item, data.value?.policy.policy.activationHours ?? 0)
  return quote ? { name: item.squad.name, hours: quote.hours, price: txbInputFromMinor(quote.minor) } : null
}
const operationMessage = computed(() => {
  const receipt = hourly.operation.receipt.value
  if (!receipt) return ''
  if (receipt.status === 'succeeded') return t('hourly.applied')
  if (receipt.status === 'queued' || receipt.status === 'processing') return t('hourly.applicationPending')
  if (receipt.status !== 'failed') return t('hourly.applicationUnconfirmed')
  const key = `hourly.result.${receipt.errorCode ?? ''}`
  return t(key) !== key ? t(key) : localizedError({ code: receipt.errorCode }, 'hourly.applicationFailed')
})
function beginConsent(): boolean {
  if (busy.value || !data.value || data.value.legacyBlocked) return false
  reviewedPolicyVersion.value = data.value.policy.version
  consentError.value = null
  return true
}
function consentCurrent(): boolean {
  const current = data.value
  if (!liveReady.value || !current || current.legacyBlocked || current.policy.version !== reviewedPolicyVersion.value) return false
  if (activating.value) {
    const target = current.squads.find(item => item.offer.groupId === activating.value?.offer.groupId)
    if (!target?.ready || !target.offer.enabled || !current.policy.policy.salesEnabled || target.offer.revision !== activating.value.offer.revision) return false
    if (target.enrollment && ['active', 'preparing'].includes(target.enrollment.status)) return false
    const quote = hourlyActivationQuote(target, current.policy.policy.activationHours)
    if (!quote || quote.hours !== activationQuote.value?.hours || quote.minor !== activationQuote.value.minor ||
      quote.rateMinor !== activationQuote.value.rateMinor || target.squad.activationRequired !== activating.value.squad.activationRequired) return false
  }
  if (disabling.value) {
    const target = current.squads.find(item => item.offer.groupId === disabling.value?.offer.groupId)
    if (!target?.enrollment || target.enrollment.id !== disabling.value.enrollment?.id || !['active', 'preparing'].includes(target.enrollment.status)) return false
  }
  return true
}
watch([data, liveReady], () => {
  if ((!activating.value && !disabling.value) || consentCurrent()) return
  codeOpen.value = false
  activating.value = null
  disabling.value = null
  disableOrigin.value = null
  if (!hourly.submitting.value) consentError.value = t('hourly.conflict')
}, { flush: 'sync' })
function activate(item: HourlySquad): void {
  if (!beginConsent()) return
  activationQuote.value = hourlyActivationQuote(item, data.value!.policy.policy.activationHours)
  activating.value = item
  if (!consentCurrent()) { activating.value = null; consentError.value = t('hourly.conflict') }
}
watch(() => hourly.operation.receipt.value, receipt => {
  if (!receipt) return
  if (receipt.status === 'succeeded') {
    const next: AccessMoment | null = pendingRelease
      ? { tone: 'released', name: pendingRelease.name }
      : pendingAcquisition ? { tone: 'acquired', ...pendingAcquisition } : null
    if (next) {
      moment.value = next
      momentKey.value++
    }
    pendingRelease = null
    pendingAcquisition = null
    return
  }
  if (receipt.status !== 'queued' && receipt.status !== 'processing') {
    pendingRelease = null
    pendingAcquisition = null
  }
})
async function completeActivation(item: HourlySquad, code?: string): Promise<void> {
  const target = acquisitionFor(item)
  if (!target) return
  pendingRelease = null
  pendingAcquisition = target
  if (!await hourly.activate(item, code)) { pendingAcquisition = null; return }
  codeOpen.value = false
  activating.value = null
}
async function confirmEnable(): Promise<void> {
  if (busy.value || !enableOpen.value || !consentCurrent() || !activating.value) return
  if (activating.value.squad.activationRequired) { codeOpen.value = true; return }
  await completeActivation(activating.value)
}
async function submitCode(code: string): Promise<void> {
  if (busy.value || !codeOpen.value || !consentCurrent() || !activating.value) return
  await completeActivation(activating.value, code)
}
function measureSquadRect(groupId: string): HourlyDisableOriginRect | null {
  if (typeof globalThis.document === 'undefined') return null
  const card = Array.from(globalThis.document.querySelectorAll('[data-hourly-group]')).find(
    (node) => node.getAttribute('data-hourly-group') === groupId,
  )
  if (!card) return null
  const { left, top, width, height } = card.getBoundingClientRect()
  return width > 0 && height > 0 ? { left, top, width, height } : null
}
function requestDisable(item: HourlySquad): void {
  if (!beginConsent()) return
  disableOrigin.value = measureSquadRect(item.offer.groupId)
  disabling.value = item
}
async function disable(): Promise<void> {
  if (!disabling.value || !consentCurrent()) return
  const target = disabling.value
  pendingAcquisition = null
  pendingRelease = { name: target.squad.name }
  if (!await hourly.disable(target)) { pendingRelease = null; return }
  disabling.value = null
  disableOrigin.value = null
}
</script>

<template>
  <section class="hourly-page" :aria-label="t('hourly.title')">
    <div v-if="loading" class="hourly-page__loading">
      <span class="sr-only" role="status">{{ $t('common.loading') }}</span>
      <SkeletonBlock height="6.2rem" />
      <div class="hourly-page__squads"><SkeletonBlock v-for="index in 3" :key="index" height="10.5rem" /></div>
    </div>
    <InlineNotice v-if="error" tone="warning">{{ error }}<UButton variant="link" :label="t('common.tryAgain')" @click="hourly.refresh()" /></InlineNotice>
    <p v-if="data && !liveReady && !error" class="hourly-page__sync" role="status"><UIcon name="i-ph-circle-notch" aria-hidden="true" />{{ t('common.loading') }}</p>
    <HourlyLegacyBlock v-if="data?.legacyBlocked" />
    <template v-else-if="data">
      <InlineNotice v-if="fundingSuspended" tone="warning" :title="t('hourly.fundingSuspendedTitle')">{{ t('hourly.fundingSuspendedBody') }}</InlineNotice>
      <InlineNotice v-if="!data.policy.policy.salesEnabled">{{ t('hourly.salesPaused') }}</InlineNotice>
      <div v-if="!data.squads.length" class="hourly-page__empty">
        <span class="hourly-page__empty-icon" aria-hidden="true"><UIcon name="i-ph-clock" /></span>
        <h3>{{ t('hourly.empty') }}</h3>
        <p>{{ t('hourly.emptyHint') }}</p>
      </div>
      <template v-else>
        <HourlySummary :squads="data.squads" :activation-hours="data.policy.policy.activationHours" />
        <CatalogFilterBar v-if="filterOptions.length > 2" v-model="activeFilter" :options="filterOptions" layout-scope="hourly" />
        <div v-if="!filteredSquads.length" class="hourly-page__filtered-empty">
          <p>{{ t('payg.filterEmpty') }}</p>
          <UButton color="neutral" variant="soft" size="sm" :label="t('payg.filterReset')" @click="activeFilter = 'all'" />
        </div>
        <div v-else class="hourly-page__squads">
          <HourlySquadCard v-for="(item, index) in filteredSquads" :key="item.offer.groupId" :style="{ '--entry-delay': `${Math.min(index, 5) * 42}ms` }" :item="item" :busy="busy" :sales-enabled="data.policy.policy.salesEnabled" :hours="hoursFor(item)" :leaving="disabling?.offer.groupId === item.offer.groupId" :acquired="moment?.tone === 'acquired' && moment.name === item.squad.name" :released="moment?.tone === 'released' && moment.name === item.squad.name" @activate="activate(item)" @disable="requestDisable(item)" />
        </div>
      </template>
      <p v-if="data.squads.length" class="hourly-page__terms"><UIcon name="i-ph-info" aria-hidden="true" /><span>{{ t('hourly.billingNote') }}</span></p>
    </template>
    <InlineNotice v-if="actionError || consentError" tone="warning">{{ actionError || consentError }}</InlineNotice>
    <HourlyMoment v-if="moment" :key="momentKey" :tone="moment.tone" :name="moment.name" :hours="moment.hours" :price="moment.price" @done="moment = null" />
    <OperationStatusNotice :receipt="hourly.operation.receipt.value" :error="hourly.operation.error.value" :checking="hourly.operation.checking.value" :message="operationMessage" @refresh="hourly.operation.refresh" />
    <ConfirmDialog v-model:open="enableOpen" :title="t('hourly.enableTitle')" :description="enableDescription" :confirm-label="t('hourly.enableConfirm')" :busy="hourly.submitting.value" :error="actionError" @confirm="confirmEnable">
      <div v-if="activating && activationQuote" class="hourly-quote-card">
        <div class="hourly-quote-card__head">
          <strong><bdi>{{ activating.squad.name }}</bdi></strong>
          <span class="hourly-quote-card__tag"><UIcon name="i-ph-infinity" aria-hidden="true" />{{ t('hourly.unmeteredTag') }}</span>
        </div>
        <dl class="hourly-quote-card__rows">
          <div><dt>{{ t('hourly.enableSummaryRate') }}</dt><dd>{{ formatMemberMoney(activating.offer.hourlyPrice) }}{{ t('hourly.perHour') }}</dd></div>
          <div><dt>{{ t('hourly.enableSummaryWindow') }}</dt><dd>{{ t('hourly.enableSummaryHours', { hours: activationQuote.hours }) }}</dd></div>
          <div class="hourly-quote-card__total"><dt>{{ t('hourly.enableSummaryTotal') }}</dt><dd>{{ formatMemberMoney({ currency: 'TXB', minor: activationQuote.minor, display: '' }) }}</dd></div>
        </dl>
      </div>
    </ConfirmDialog>
    <SquadActivationDialog v-model:open="codeOpen" :squad="activating?.squad ?? null" :busy="hourly.submitting.value" :error="actionError" @submit="submitCode" @cancel="activating = null" />
    <HourlyDisableDialog v-model:open="disableOpen" :squad="disabling" :origin-rect="disableOrigin" :title="t('hourly.disableTitle')" :description="t('hourly.disableWarning')" :confirm-label="t('hourly.disable')" :busy="hourly.submitting.value" :error="actionError" @confirm="disable" />
  </section>
</template>

<style scoped>
.hourly-page { display: grid; gap: .75rem; min-width: 0; }
.hourly-page__loading { display: grid; gap: .75rem; }
.hourly-page__sync { display: flex; align-items: center; justify-content: flex-end; gap: .32rem; margin: 0; color: var(--text-faint); font-size: .75rem; }
.hourly-page__sync :deep(.iconify) { animation: hourly-sync 1s linear infinite; }
.hourly-page__terms { display: inline-flex; align-items: flex-start; gap: .4rem; margin: .15rem 0 0; color: var(--text-muted); font-size: .78rem; line-height: 1.5; text-wrap: pretty; }
.hourly-page__terms :deep(.iconify) { flex: 0 0 auto; margin-top: .16rem; color: var(--text-faint); font-size: .9rem; }
.hourly-page__empty, .hourly-page__filtered-empty { display: grid; justify-items: center; gap: .5rem; padding: 2rem 1.25rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); text-align: center; }
.hourly-page__empty-icon { display: grid; place-items: center; width: 2.75rem; height: 2.75rem; border-radius: 50%; border: 1px solid var(--accent-line); background: var(--accent-soft); color: var(--accent-strong); font-size: 1.25rem; }
.hourly-page__empty h3 { margin: 0; color: var(--text-strong); font-size: .96rem; font-weight: 650; }
.hourly-page__empty p, .hourly-page__filtered-empty p { margin: 0; max-width: 40ch; color: var(--text-muted); font-size: .82rem; line-height: 1.5; text-wrap: pretty; }
.hourly-page__squads { display: grid; gap: .7rem; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); align-items: stretch; }
.hourly-page__squads > * { animation: hourly-component 260ms cubic-bezier(.2, 0, 0, 1) both; animation-delay: var(--entry-delay, 0ms); }
.hourly-quote-card { display: grid; gap: .65rem; padding: .85rem .95rem; border: 1px solid var(--accent-line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.hourly-quote-card__head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .45rem; }
.hourly-quote-card__head strong { color: var(--text-strong); font-size: .92rem; font-weight: 650; }
.hourly-quote-card__tag { display: inline-flex; align-items: center; gap: .25rem; padding: .12rem .48rem; border-radius: 999px; background: var(--accent-soft); color: var(--accent-strong); font-size: .75rem; font-weight: 600; }
.hourly-quote-card__rows { display: grid; gap: .45rem; margin: 0; padding-top: .55rem; border-top: 1px solid var(--line); }
.hourly-quote-card__rows > div { display: flex; align-items: baseline; justify-content: space-between; gap: .75rem; font-size: .8rem; }
.hourly-quote-card__rows dt { color: var(--text-muted); }
.hourly-quote-card__rows dd { margin: 0; color: var(--text); font-family: var(--font-mono); font-weight: 600; font-variant-numeric: tabular-nums; }
.hourly-quote-card__total { padding-top: .45rem; border-top: 1px dashed var(--line); }
.hourly-quote-card__total dd { color: var(--accent-strong); font-size: .96rem; font-weight: 700; }
@media (min-width: 900px) { .hourly-page__squads { gap: .85rem; } }
@keyframes hourly-component { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
@keyframes hourly-sync { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .hourly-page__squads > *, .hourly-page__sync :deep(.iconify) { animation: none; } }
</style>
