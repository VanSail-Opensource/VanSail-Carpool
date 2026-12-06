<script setup lang="ts">
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { formatMemberMoney } from '@/utils/displayCurrency'

defineProps<{ trafficBytes: string; spent: Parameters<typeof formatMemberMoney>[0]; balance: Parameters<typeof formatMemberMoney>[0]; squadCount: number }>()
const { t } = useI18n()
</script>

<template>
  <section class="payg-summary" :aria-label="t('payg.window')">
    <div class="payg-summary__top">
      <span class="payg-summary__window"><span class="payg-summary__live" aria-hidden="true" />{{ t('payg.window') }}</span>
      <span class="payg-summary__count">{{ t('payg.squadCount', { count: squadCount }) }}</span>
    </div>
    <div class="payg-summary__flow">
      <div class="payg-summary__metric">
        <span class="payg-summary__label"><UIcon name="i-ph-arrows-down-up" aria-hidden="true" />{{ t('payg.traffic') }}</span>
        <strong :key="trafficBytes">{{ formatBytes(trafficBytes) }}</strong>
      </div>
      <span class="payg-summary__arrow" aria-hidden="true"><i /><i /><i /></span>
      <div class="payg-summary__metric payg-summary__metric--cost">
        <span class="payg-summary__label"><UIcon name="i-ph-coins" aria-hidden="true" />{{ t('payg.spent') }}</span>
        <strong :key="spent.minor">{{ formatMemberMoney(spent) }}</strong>
      </div>
    </div>
    <div class="payg-summary__footer">
      <span>{{ t('payg.valueHint') }}</span>
      <span class="payg-summary__balance"><span>{{ t('payg.balance') }}</span><strong>{{ formatMemberMoney(balance) }}</strong></span>
    </div>
  </section>
</template>

<style scoped>
.payg-summary { display: grid; gap: .55rem; padding: .85rem .9rem; border: 1px solid var(--accent-line); border-radius: var(--radius-panel); background: color-mix(in srgb, var(--accent-soft) 38%, var(--surface)); }
.payg-summary__top, .payg-summary__footer { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-width: 0; }
.payg-summary__window { display: inline-flex; align-items: center; gap: .38rem; color: var(--text-muted); font: 650 .66rem var(--font-mono); letter-spacing: .05em; text-transform: uppercase; }
.payg-summary__live { width: .38rem; height: .38rem; border-radius: 50%; background: var(--accent); animation: payg-summary-live 2.4s ease-in-out infinite; }
.payg-summary__count { color: var(--text-faint); font: .66rem var(--font-mono); white-space: nowrap; }
.payg-summary__flow { display: flex; align-items: center; justify-content: space-between; gap: .7rem; min-width: 0; }
.payg-summary__metric { display: grid; gap: .16rem; min-width: 0; }
.payg-summary__metric--cost { text-align: end; }
.payg-summary__label { display: inline-flex; align-items: center; gap: .3rem; color: var(--text-muted); font-size: .7rem; }
.payg-summary__label :deep(.iconify) { color: var(--accent); font-size: .85rem; }
.payg-summary__metric--cost .payg-summary__label { justify-content: flex-end; }
.payg-summary__metric strong { color: var(--text); font: 600 1.3rem var(--font-mono); line-height: 1.15; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.payg-summary__arrow { display: inline-flex; align-items: center; gap: .15rem; color: var(--accent); font-size: .6rem; }
.payg-summary__arrow i { width: .3rem; height: .3rem; border-top: 1.5px solid currentColor; border-right: 1.5px solid currentColor; transform: rotate(45deg); animation: payg-summary-flow 1.7s ease-in-out infinite; }
.payg-summary__arrow i:nth-child(2) { animation-delay: .16s; opacity: .7; }
.payg-summary__arrow i:nth-child(3) { animation-delay: .32s; opacity: .45; }
.payg-summary__footer { padding-top: .1rem; border-top: 1px solid color-mix(in srgb, var(--accent-line) 60%, transparent); color: var(--text-faint); font-size: .68rem; line-height: 1.4; }
.payg-summary__balance { display: inline-flex; align-items: baseline; gap: .3rem; flex: 0 0 auto; }
.payg-summary__balance strong { color: var(--text-muted); font-family: var(--font-mono); font-weight: 600; }
@keyframes payg-summary-live { 0%, 100% { opacity: .4; } 50% { opacity: 1; } }
@keyframes payg-summary-flow { 0%, 100% { opacity: .25; } 50% { opacity: 1; } }
@media (max-width: 359px) {
  .payg-summary__footer { flex-direction: column; align-items: flex-start; }
}
@media (prefers-reduced-motion: reduce) {
  .payg-summary__live, .payg-summary__arrow i { animation: none; opacity: .8; }
}
</style>
