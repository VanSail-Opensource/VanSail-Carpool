<script setup lang="ts">
import { computed } from 'vue'
import type { HourlySquad } from '@/api/hourly'
import SquadPricingCard from '@/components/catalog/SquadPricingCard.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'
import { formatDateTime } from '@/utils/format'
import { hourlyActivationQuote } from './hourlyHours'
const props = defineProps<{ item: HourlySquad; busy: boolean; salesEnabled: boolean; hours: number; leaving?: boolean; acquired?: boolean; released?: boolean }>()
defineEmits<{ activate: []; disable: [] }>()
const { t } = useI18n()
const enrolled = computed(() => props.item.enrollment?.status === 'active' || props.item.enrollment?.status === 'preparing')
const canActivate = computed(() => !enrolled.value && props.salesEnabled && props.item.ready && props.item.offer.enabled && hourlyActivationQuote(props.item, props.hours) !== null)
// A preparing enrollment can coexist with a full stock limit: the paid hour
// continues while only new activations are refused.
const capacityContinues = computed(() => enrolled.value && props.item.reasonCode === 'capacity')
const statusTone = computed<'success' | 'warning' | 'danger' | null>(() => {
  switch (props.item.enrollment?.status) {
    case 'active': return 'success'
    case 'preparing': return 'warning'
    case 'funding_suspended': return 'danger'
    default: return null
  }
})
const statusLabel = computed(() => statusTone.value ? t(`hourly.status.${props.item.enrollment?.status ?? ''}`) : '')
const reason = computed(() => {
  const key = `hourly.reasons.${props.item.reasonCode}`
  return props.item.reasonCode && t(key) !== key ? t(key) : t('hourly.notReady')
})
</script>

<template>
  <SquadPricingCard :squad="item.squad" :selected="false" :included="false" informational :data-hourly-group="item.offer.groupId" class="hourly-squad" :class="{ 'hourly-squad--enrolled': enrolled, 'hourly-squad--acquired': acquired, 'hourly-squad--leaving': leaving, 'hourly-squad--released': released }">
    <template #status>
      <StatusBadge v-if="statusTone" :tone="statusTone" :label="statusLabel" />
    </template>
    <template #price>
      <span class="hourly-squad__price"><strong>{{ formatMemberMoney(item.offer.hourlyPrice) }}</strong><small>{{ t('hourly.perHour') }}</small></span>
    </template>
    <span v-if="leaving" class="hourly-squad__veil" aria-hidden="true"><i /><i /><i /></span>
    <div class="hourly-squad__facts">
      <span v-if="enrolled && item.enrollment?.paidThrough"><UIcon name="i-ph-calendar-check" aria-hidden="true" />{{ t('hourly.paidThrough', { at: formatDateTime(item.enrollment.paidThrough) }) }}</span>
      <span v-if="enrolled"><UIcon name="i-ph-arrows-clockwise" aria-hidden="true" />{{ t('hourly.renewsWhileIdle', { rate: formatMemberMoney(item.offer.hourlyPrice) }) }}</span>
      <span v-if="!enrolled && item.requiredBalance"><UIcon name="i-ph-wallet" aria-hidden="true" />{{ t('hourly.requiredBalance', { price: formatMemberMoney(item.requiredBalance), hours }) }}</span>
    </div>
    <div class="hourly-squad__actions">
      <span v-if="capacityContinues" class="hourly-squad__reason"><UIcon name="i-ph-info" aria-hidden="true" />{{ t('hourly.capacityContinuity') }}</span>
      <span v-else-if="!enrolled && !canActivate" class="hourly-squad__reason"><UIcon name="i-ph-info" aria-hidden="true" />{{ reason }}</span>
      <UButton
        class="hourly-squad__action"
        :color="enrolled ? 'neutral' : 'primary'"
        :variant="enrolled ? 'outline' : 'solid'"
        :icon="enrolled ? 'i-ph-stop-circle' : 'i-ph-lightning'"
        :label="enrolled ? t('hourly.disableAccess') : t('hourly.enableAccess')"
        :aria-label="t(enrolled ? 'hourly.disableNamed' : 'hourly.enableNamed', { name: item.squad.name })"
        :disabled="busy || (!enrolled && !canActivate)"
        :data-haptic="enrolled ? 'open' : 'confirm'"
        @click="enrolled ? $emit('disable') : $emit('activate')"
      />
    </div>
  </SquadPricingCard>
</template>

<style scoped>
.hourly-squad { align-self: stretch; transition: transform 200ms cubic-bezier(.22, 1, .36, 1), border-color 200ms ease, background-color 200ms ease, filter 320ms ease, opacity 320ms ease; }
.hourly-squad--enrolled { border-color: color-mix(in srgb, var(--accent) 34%, var(--line)); background: color-mix(in srgb, var(--accent) 4%, var(--surface-raised)); }
.hourly-squad--acquired { overflow: hidden; animation: hourly-acquired-glow 1.5s cubic-bezier(.22, 1, .36, 1) both; }
.hourly-squad--acquired::after { content: ''; position: absolute; inset: 0; border-radius: inherit; pointer-events: none; background: linear-gradient(105deg, transparent 28%, color-mix(in srgb, var(--accent) 24%, transparent) 48%, transparent 68%); transform: translateX(-130%); animation: hourly-acquired-sweep 880ms 100ms cubic-bezier(.22, 1, .36, 1) both; }
.hourly-squad--leaving { filter: saturate(.18) brightness(.72); opacity: .44; border-style: dashed; border-color: color-mix(in srgb, #7492b8 42%, var(--line)); transform: scale(.985); }
.hourly-squad--released { filter: saturate(.15); opacity: .58; transition-duration: 720ms; }
.hourly-squad__veil { position: absolute; inset: 0; z-index: 0; overflow: hidden; border-radius: inherit; pointer-events: none; background: linear-gradient(to bottom, color-mix(in srgb, #1c2838 28%, transparent), transparent 68%); animation: hourly-leave-veil 480ms ease-out both; }
.hourly-squad__veil i { display: none; }
.hourly-squad__price { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: flex-end; gap: 0.2rem; }
.hourly-squad__price strong { font: 600 1.05rem var(--font-mono); overflow-wrap: anywhere; }
.hourly-squad__price small { color: var(--text-muted); font-size: 0.65rem; white-space: nowrap; }
.hourly-squad__facts { display: grid; gap: 0.36rem; color: var(--text-muted); font-size: 0.74rem; line-height: 1.45; font-variant-numeric: tabular-nums; }
.hourly-squad__facts > span { display: inline-flex; align-items: flex-start; gap: 0.34rem; min-width: 0; }
.hourly-squad__facts > span .iconify { flex: 0 0 auto; margin-top: 0.16rem; color: var(--text-faint); font-size: 0.85rem; }
.hourly-squad__actions { display: flex; flex-wrap: wrap; align-items: center; gap: 0.5rem 0.75rem; margin-top: 0.1rem; }
.hourly-squad__reason { display: inline-flex; align-items: flex-start; gap: 0.28rem; flex: 1 1 12rem; min-width: 0; color: var(--warning); font-size: 0.73rem; line-height: 1.45; }
.hourly-squad__reason .iconify { flex: 0 0 auto; margin-top: 0.14rem; color: inherit; font-size: 0.85rem; }
.hourly-squad__action { margin-inline-start: auto; min-height: 2.75rem; transition: transform 140ms cubic-bezier(.22, 1, .36, 1), box-shadow 180ms ease; }
.hourly-squad__action:active { transform: scale(0.97); }
@media (hover: hover) { .hourly-squad:not(.hourly-squad--leaving):not(.hourly-squad--released):hover { transform: translateY(-1px); } }
@media (max-width: 430px) { .hourly-squad__action { width: 100%; } }
@media (prefers-reduced-motion: reduce) {
  .hourly-squad { transition: none; }
  .hourly-squad--acquired, .hourly-squad--acquired::after { animation: none; }
  .hourly-squad__veil, .hourly-squad__veil i { animation: none; }
  .hourly-squad__veil i { display: none; }
  .hourly-squad__action { transition: none; }
  .hourly-squad__action:active, .hourly-squad:hover { transform: none; }
}
@keyframes hourly-acquired-glow { 0% { border-color: color-mix(in srgb, var(--accent) 70%, var(--line)); box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 30%, transparent); } 35% { box-shadow: 0 0 0 0.35rem color-mix(in srgb, var(--accent) 12%, transparent); } 100% { box-shadow: 0 0 0 0 transparent; } }
@keyframes hourly-acquired-sweep { to { transform: translateX(130%); } }
@keyframes hourly-leave-veil { from { opacity: 0; } to { opacity: 1; } }
@keyframes hourly-leave-fall { 0% { opacity: 0; transform: translateY(-0.2rem) scale(0.6); } 20% { opacity: 1; } 100% { opacity: 0; transform: translateY(2.4rem) scale(0.85); } }
</style>
