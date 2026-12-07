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
    <span v-if="leaving" class="hourly-squad__veil" aria-hidden="true" />
    <div class="hourly-squad__facts">
      <span v-if="enrolled && item.enrollment?.paidThrough"><UIcon name="i-ph-calendar-check" aria-hidden="true" />{{ t('hourly.paidThrough', { at: formatDateTime(item.enrollment.paidThrough) }) }}</span>
      <span v-if="enrolled"><UIcon name="i-ph-arrows-clockwise" aria-hidden="true" />{{ t('hourly.renewsWhileIdle', { rate: formatMemberMoney(item.offer.hourlyPrice) }) }}</span>
      <span v-if="!enrolled && item.requiredBalance"><UIcon name="i-ph-wallet" aria-hidden="true" />{{ t('hourly.requiredBalance', { price: formatMemberMoney(item.requiredBalance), hours }) }}</span>
      <span v-if="!enrolled" class="hourly-squad__unmetered"><UIcon name="i-ph-infinity" aria-hidden="true" />{{ t('hourly.unmeteredTag') }}</span>
    </div>
    <div class="hourly-squad__actions">
      <span v-if="capacityContinues" class="hourly-squad__reason"><UIcon name="i-ph-info" aria-hidden="true" /><span>{{ t('hourly.capacityContinuity') }}</span></span>
      <span v-else-if="!enrolled && !canActivate" class="hourly-squad__reason"><UIcon name="i-ph-warning-circle" aria-hidden="true" /><span>{{ reason }}</span></span>
      <UButton
        class="hourly-squad__action"
        :class="{ 'hourly-squad__action--stop': enrolled }"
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
.hourly-squad { align-self: stretch; transition: transform 200ms cubic-bezier(.2, 0, 0, 1), border-color 200ms ease-out, background-color 200ms ease-out, filter 280ms ease-out, opacity 280ms ease-out; }
.hourly-squad--enrolled { border-color: color-mix(in srgb, var(--accent) 44%, var(--line)); background: radial-gradient(85% 65% at 0% 0%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 65%), var(--surface-raised); }
.hourly-squad--acquired { overflow: hidden; animation: hourly-acquired-glow 1.4s cubic-bezier(.2, 0, 0, 1) both; }
.hourly-squad--acquired::after { content: ''; position: absolute; inset: 0; border-radius: inherit; pointer-events: none; background: linear-gradient(105deg, transparent 28%, color-mix(in srgb, var(--accent) 26%, transparent) 48%, transparent 68%); transform: translateX(-130%); animation: hourly-acquired-sweep 820ms 100ms cubic-bezier(.2, 0, 0, 1) both; }
.hourly-squad--leaving { filter: saturate(.25) brightness(.78); opacity: .52; border-style: dashed; border-color: var(--line-strong); transform: scale(.985); }
.hourly-squad--released { filter: saturate(.2); opacity: .64; transition-duration: 460ms; }
.hourly-squad__veil { position: absolute; inset: 0; z-index: 0; overflow: hidden; border-radius: inherit; pointer-events: none; background: linear-gradient(to bottom, color-mix(in srgb, var(--surface) 34%, transparent), transparent 68%); }
.hourly-squad__price { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: flex-end; gap: 0.2rem; }
.hourly-squad__price strong { font: 650 1.24rem var(--font-mono); letter-spacing: -.025em; color: var(--text-strong); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.hourly-squad__price small { color: var(--text-muted); font-size: 0.76rem; white-space: nowrap; }
.hourly-squad__facts { display: grid; gap: 0.38rem; padding: 0.62rem 0.72rem; border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); border: 1px solid color-mix(in srgb, var(--line) 78%, transparent); color: var(--text-muted); font-size: 0.78rem; line-height: 1.45; font-variant-numeric: tabular-nums; }
.hourly-squad__facts > span { display: inline-flex; align-items: flex-start; gap: 0.36rem; min-width: 0; }
.hourly-squad__facts > span :deep(.iconify) { flex: 0 0 auto; margin-top: 0.16rem; color: var(--text-faint); font-size: 0.92rem; }
.hourly-squad__unmetered { color: var(--accent-strong); font-weight: 550; }
.hourly-squad__unmetered :deep(.iconify) { color: var(--accent) !important; }
.hourly-squad__actions { display: flex; flex-wrap: wrap; align-items: center; gap: 0.55rem 0.75rem; margin-top: 0.45rem; }
.hourly-squad__reason { display: inline-flex; align-items: flex-start; gap: 0.36rem; flex: 1 1 13rem; min-width: 0; padding: 0.42rem 0.6rem; border-radius: var(--radius-chip, 8px); border: 1px solid color-mix(in srgb, var(--warning) 28%, var(--line)); background: color-mix(in srgb, var(--warning-soft) 68%, var(--canvas-soft)); color: var(--warning); font-size: 0.76rem; line-height: 1.4; }
.hourly-squad__reason :deep(.iconify) { flex: 0 0 auto; margin-top: 0.14rem; color: inherit; font-size: 0.92rem; }
.hourly-squad__action { margin-inline-start: auto; min-height: 2.75rem; -webkit-tap-highlight-color: transparent; transition: transform var(--press-duration, 150ms) ease-out, border-color 150ms ease-out, color 150ms ease-out; }
.hourly-squad__action:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
@media (hover: hover) and (pointer: fine) {
  .hourly-squad:not(.hourly-squad--leaving):not(.hourly-squad--released):hover { transform: translateY(-2px); }
  .hourly-squad__action--stop:not(:disabled):hover { border-color: color-mix(in srgb, var(--danger) 55%, var(--line)); color: var(--danger); }
}
@media (max-width: 430px) { .hourly-squad__action { width: 100%; } }
@media (prefers-reduced-motion: no-preference) {
  .hourly-squad__veil { animation: hourly-leave-veil 420ms ease-out both; }
}
@media (prefers-reduced-motion: reduce) {
  .hourly-squad { transition: none; }
  .hourly-squad--acquired, .hourly-squad--acquired::after { animation: none; }
  .hourly-squad__action { transition: none; }
  .hourly-squad__action:active, .hourly-squad:hover { transform: none; }
}
@keyframes hourly-acquired-glow { 0% { border-color: color-mix(in srgb, var(--accent) 70%, var(--line)); box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 30%, transparent); } 35% { box-shadow: 0 0 0 0.35rem color-mix(in srgb, var(--accent) 12%, transparent); } 100% { box-shadow: 0 0 0 0 transparent; } }
@keyframes hourly-acquired-sweep { to { transform: translateX(130%); } }
@keyframes hourly-leave-veil { from { opacity: 0; } to { opacity: 1; } }
</style>
