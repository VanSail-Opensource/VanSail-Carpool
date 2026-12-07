<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { formatMemberMoney } from '@/utils/displayCurrency'

const props = defineProps<{
  trafficBytes: string
  spent: Parameters<typeof formatMemberMoney>[0]
  balance: Parameters<typeof formatMemberMoney>[0]
  squadCount: number
  readyCount?: number
}>()
const { t } = useI18n()
const needsTopUp = computed(() => /^-?\d+$/.test(props.balance.minor) && BigInt(props.balance.minor) <= 0n)
const countLabel = computed(() => props.readyCount !== undefined
  ? t('payg.readyCount', { ready: props.readyCount, total: props.squadCount })
  : t('payg.squadCount', { count: props.squadCount }))
</script>

<template>
  <section class="payg-summary" :aria-label="t('payg.window')">
    <div class="payg-summary__top">
      <span class="payg-summary__window"><span class="payg-summary__live" aria-hidden="true" />{{ t('payg.window') }}</span>
      <span class="payg-summary__count">{{ countLabel }}</span>
    </div>
    <div class="payg-summary__grid">
      <div class="payg-summary__metric">
        <span class="payg-summary__label"><UIcon name="i-ph-arrows-down-up" aria-hidden="true" />{{ t('payg.traffic') }}</span>
        <strong :key="trafficBytes" class="payg-summary__value">{{ formatBytes(trafficBytes) }}</strong>
      </div>
      <div class="payg-summary__metric">
        <span class="payg-summary__label"><UIcon name="i-ph-coins" aria-hidden="true" />{{ t('payg.spent') }}</span>
        <strong :key="spent.minor" class="payg-summary__value">{{ formatMemberMoney(spent) }}</strong>
      </div>
      <div class="payg-summary__metric payg-summary__metric--balance">
        <span class="payg-summary__label"><UIcon name="i-ph-wallet" aria-hidden="true" />{{ t('payg.balance') }}</span>
        <strong :class="{ 'payg-summary__low': needsTopUp }" class="payg-summary__value">{{ formatMemberMoney(balance) }}</strong>
        <span v-if="needsTopUp" class="payg-summary__low-hint"><UIcon name="i-ph-warning-circle" aria-hidden="true" />{{ t('payg.lowBalanceHint') }}</span>
      </div>
    </div>
    <div class="payg-summary__footer">
      <span class="payg-summary__value-line"><UIcon name="i-ph-shield-check" aria-hidden="true" />{{ t('payg.valueHint') }}</span>
      <span class="payg-summary__rule">{{ t('payg.blockRuleShort') }}</span>
    </div>
  </section>
</template>

<style scoped>
.payg-summary {
  display: grid;
  gap: .75rem;
  padding: .95rem 1.05rem;
  border: 1px solid var(--accent-line);
  border-radius: var(--radius-panel);
  background: radial-gradient(85% 95% at 0% 0%, color-mix(in srgb, var(--accent) 11%, transparent), transparent 68%), var(--surface);
}
.payg-summary__top, .payg-summary__footer { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .45rem .7rem; min-width: 0; }
.payg-summary__window { display: inline-flex; align-items: center; gap: .42rem; color: var(--text-muted); font: 600 .75rem var(--font-mono); letter-spacing: .05em; text-transform: uppercase; }
.payg-summary__live { width: .42rem; height: .42rem; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent); }
.payg-summary__count { padding: .14rem .55rem; border-radius: 999px; border: 1px solid color-mix(in srgb, var(--accent) 28%, var(--line)); background: color-mix(in srgb, var(--accent-soft) 55%, var(--canvas-soft)); color: var(--accent-strong); font: 600 .75rem var(--font-mono); font-variant-numeric: tabular-nums; white-space: nowrap; }
.payg-summary__grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); border: 1px solid color-mix(in srgb, var(--line) 80%, transparent); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); overflow: hidden; }
.payg-summary__metric { display: grid; gap: .25rem; min-width: 0; padding: .72rem .85rem; }
.payg-summary__metric + .payg-summary__metric { border-inline-start: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
.payg-summary__label { display: inline-flex; align-items: center; gap: .32rem; color: var(--text-muted); font-size: .75rem; line-height: 1.3; }
.payg-summary__label :deep(.iconify) { color: var(--accent); font-size: .92rem; flex: none; }
.payg-summary__value { color: var(--text-strong); font: 650 1.22rem var(--font-mono); line-height: 1.18; letter-spacing: -.02em; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; animation: payg-summary-tick 220ms cubic-bezier(.2, 0, 0, 1); }
.payg-summary__low { color: var(--warning); }
.payg-summary__low-hint { display: inline-flex; align-items: center; gap: .24rem; color: var(--warning); font-size: .75rem; line-height: 1.35; }
.payg-summary__low-hint :deep(.iconify) { flex: none; font-size: .85rem; }
.payg-summary__footer { color: var(--text-muted); font-size: .78rem; line-height: 1.45; }
.payg-summary__value-line { display: inline-flex; align-items: center; gap: .36rem; min-width: 0; }
.payg-summary__value-line :deep(.iconify) { flex: none; color: var(--accent); font-size: .95rem; }
.payg-summary__rule { color: var(--text-faint); font: 550 .75rem var(--font-mono); font-variant-numeric: tabular-nums; }
@keyframes payg-summary-tick { from { opacity: .6; transform: translateY(4px); } to { opacity: 1; transform: none; } }
@media (max-width: 520px) {
  .payg-summary { padding: .85rem .9rem; }
  .payg-summary__grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .payg-summary__metric { padding: .65rem .72rem; }
  .payg-summary__metric--balance { grid-column: 1 / -1; border-inline-start: 0; border-top: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
}
@media (prefers-reduced-motion: reduce) {
  .payg-summary__value { animation: none; }
}
</style>
