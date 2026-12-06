<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { HourlySquad } from '@/api/hourly'
import InlineNotice from '@/components/common/InlineNotice.vue'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import SquadActivationDialog from '@/components/catalog/SquadActivationDialog.vue'
import { localizedError, useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'
import { txbInputFromMinor } from '@/utils/format'
import { hourlyActivationQuote, hourlyRequiredHours } from './hourlyHours'
import HourlyLegacyBlock from './HourlyLegacyBlock.vue'
import HourlySquadCard from './HourlySquadCard.vue'
import { useHourly } from './useHourly'

const { t } = useI18n()
const hourly = useHourly()
const { value: data, loading, error, liveReady, busy, actionError } = hourly
const disabling = shallowRef<HourlySquad | null>(null)
const activating = shallowRef<HourlySquad | null>(null)
const codeOpen = shallowRef(false)
const activationQuote = shallowRef<ReturnType<typeof hourlyActivationQuote>>(null)
const reviewedPolicyVersion = shallowRef<string | null>(null)
const consentError = shallowRef<string | null>(null)
const disableOpen = computed({ get: () => disabling.value !== null, set: value => { if (!value) disabling.value = null } })
const enableOpen = computed({ get: () => activating.value !== null && !codeOpen.value, set: value => { if (!value) activating.value = null } })
const enableDescription = computed(() => activationQuote.value ? t('hourly.enableWarning', {
  name: activating.value?.squad.name ?? '', hours: activationQuote.value.hours,
  price: txbInputFromMinor(activationQuote.value.minor), rate: txbInputFromMinor(activationQuote.value.rateMinor),
}) : '')
const fundingSuspended = computed(() => data.value?.squads.some(item => item.enrollment?.status === 'funding_suspended') ?? false)
const activeCount = computed(() => data.value?.squads.filter(item => item.enrollment && ['active', 'preparing'].includes(item.enrollment.status)).length ?? 0)
function hoursFor(item: HourlySquad): number {
  return hourlyRequiredHours(item.offer, data.value?.policy.policy.activationHours ?? 0)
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
// Refreshes cannot silently replace the policy, paid enrollment, or gated offer
// that the member reviewed before opening a destructive/billing dialog.
watch([data, liveReady], () => {
  if ((!activating.value && !disabling.value) || consentCurrent()) return
  codeOpen.value = false
  activating.value = null
  disabling.value = null
  if (!hourly.submitting.value) consentError.value = t('hourly.conflict')
}, { flush: 'sync' })
function activate(item: HourlySquad): void {
  if (!beginConsent()) return
  activationQuote.value = hourlyActivationQuote(item, data.value!.policy.policy.activationHours)
  activating.value = item
  if (!consentCurrent()) { activating.value = null; consentError.value = t('hourly.conflict') }
}
async function confirmEnable(): Promise<void> {
  if (busy.value || !enableOpen.value || !consentCurrent() || !activating.value) return
  if (activating.value.squad.activationRequired) codeOpen.value = true
  else if (await hourly.activate(activating.value)) activating.value = null
}
async function submitCode(code: string): Promise<void> {
  if (busy.value || !codeOpen.value || !consentCurrent()) return
  if (activating.value && await hourly.activate(activating.value, code)) { codeOpen.value = false; activating.value = null }
}
function requestDisable(item: HourlySquad): void {
  if (beginConsent()) disabling.value = item
}
async function disable(): Promise<void> {
  if (!disabling.value || !consentCurrent()) return
  if (disabling.value && await hourly.disable(disabling.value)) disabling.value = null
}
</script>

<template>
  <section class="hourly-page" :aria-label="t('hourly.title')">
    <div v-if="loading"><span class="sr-only" role="status">{{ $t('common.loading') }}</span><SkeletonBlock height="12rem" /><SkeletonBlock height="9rem" /></div>
    <InlineNotice v-if="error" tone="warning">{{ error }}<UButton variant="link" :label="t('common.tryAgain')" @click="hourly.refresh()" /></InlineNotice>
    <p v-if="data && !liveReady && !error" class="hourly-page__sync" role="status"><UIcon name="i-ph-circle-notch" aria-hidden="true" />{{ t('common.loading') }}</p>
    <HourlyLegacyBlock v-if="data?.legacyBlocked" />
    <template v-else-if="data">
      <InlineNotice v-if="fundingSuspended" tone="warning" :title="t('hourly.fundingSuspendedTitle')">{{ t('hourly.fundingSuspendedBody') }}</InlineNotice>
      <InlineNotice v-if="!data.policy.policy.salesEnabled">{{ t('hourly.salesPaused') }}</InlineNotice>
      <div class="hourly-page__summary">
        <span class="hourly-page__balance"><UIcon name="i-ph-wallet" aria-hidden="true" />{{ t('hourly.balance', { amount: formatMemberMoney(data.balance) }) }}</span>
        <span v-if="activeCount" class="hourly-page__active"><UIcon name="i-ph-clock-countdown" aria-hidden="true" />{{ t('hourly.activeCount', { count: activeCount }) }}</span>
      </div>
      <p v-if="!data.squads.length" class="hourly-page__terms hourly-page__empty">{{ t('hourly.empty') }}</p>
      <div v-else class="hourly-page__squads">
        <HourlySquadCard v-for="(item, index) in data.squads" :key="item.offer.groupId" :style="{ '--entry-delay': `${Math.min(index, 5) * 30}ms` }" :item="item" :busy="busy" :sales-enabled="data.policy.policy.salesEnabled" :hours="hoursFor(item)" @activate="activate(item)" @disable="requestDisable(item)" />
      </div>
      <p v-if="data.squads.length" class="hourly-page__terms">{{ t('hourly.billingNote') }}</p>
    </template>
    <InlineNotice v-if="actionError || consentError" tone="warning">{{ actionError || consentError }}</InlineNotice>
    <OperationStatusNotice :receipt="hourly.operation.receipt.value" :error="hourly.operation.error.value" :checking="hourly.operation.checking.value" :message="operationMessage" @refresh="hourly.operation.refresh" />
    <ConfirmDialog v-model:open="enableOpen" :title="t('hourly.enableTitle')" :description="enableDescription" :confirm-label="t('hourly.enableConfirm')" :busy="hourly.submitting.value" :error="actionError" @confirm="confirmEnable" />
    <SquadActivationDialog v-model:open="codeOpen" :squad="activating?.squad ?? null" :busy="hourly.submitting.value" :error="actionError" @submit="submitCode" @cancel="activating = null" />
    <ConfirmDialog v-model:open="disableOpen" :title="t('hourly.disableTitle')" :description="t('hourly.disableWarning')" :confirm-label="t('hourly.disable')" :busy="hourly.submitting.value" :error="actionError" danger @confirm="disable" />
  </section>
</template>

<style scoped>
.hourly-page { display: grid; gap: 0.6rem; min-width: 0; }
.hourly-page__sync { display: flex; align-items: center; justify-content: flex-end; gap: .3rem; margin: 0; color: var(--text-faint); font-size: .7rem; }
.hourly-page__sync .iconify { animation: hourly-sync 1s linear infinite; }
.hourly-page__summary { display: flex; flex-wrap: wrap; align-items: center; gap: .35rem 1rem; color: var(--text-muted); font-size: .78rem; }
.hourly-page__summary > span { display: inline-flex; align-items: center; gap: .3rem; min-width: 0; }
.hourly-page__summary .iconify { flex: none; color: var(--text-faint); font-size: .9rem; }
.hourly-page__balance { font-family: var(--font-mono); color: var(--text); }
.hourly-page__active { margin-inline-start: auto; }
.hourly-page__terms { margin: 0.4rem 0 0; color: var(--text-muted); font-size: 0.82rem; line-height: 1.6; }
.hourly-page__empty { padding-block: 1.5rem; text-align: center; }
.hourly-page__squads { display: grid; gap: .65rem; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); align-items: stretch; }
.hourly-page__squads > * { animation: hourly-component 220ms ease-out both; animation-delay: var(--entry-delay, 0ms); }
@media (min-width: 900px) { .hourly-page__squads { gap: .8rem; } }
@keyframes hourly-component { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: translateY(0); } }
@keyframes hourly-sync { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .hourly-page__squads > *, .hourly-page__sync .iconify { animation: none; } }
</style>
