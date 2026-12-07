<script setup lang="ts">
import { computed } from 'vue'
import type { FeaturePaymentOrder } from '@/api/features'
import type { PaymentConfirmationPhase } from '@/composables/usePaymentConfirmation'
import { useI18n } from '@/i18n'
import { formatMoney } from '@/utils/format'

const props = defineProps<{ amount: FeaturePaymentOrder['txb']; hideDone?: boolean; phase: PaymentConfirmationPhase; progress: number; kind?: 'transfer' | 'credit' }>()
const emit = defineEmits<{ done: [] }>()
const { t } = useI18n()
const checkProgress = computed(() => Math.max(0, Math.min(1, (props.progress - 0.7) / 0.3)))
const detected = computed(() => ['waiting', 'coins'].includes(props.phase))
const phaseLabel = computed(() => {
  if (detected.value) return props.kind === 'credit' ? t('cryptoPayment.creditApplied') : t('cryptoPayment.transferDetected')
  return t('cryptoPayment.balanceCredited')
})
const coins = computed(() => Array.from({ length: 7 }, (_, index) => {
  const travel = Math.max(0, Math.min(1, (props.progress / 0.7 - index * 0.065) / 0.58))
  const start = (index % 2 === 0 ? -1 : 1) * (32 + index * 7)
  const x = 120 + start * (1 - travel) ** 2
  const y = 20 + index % 3 * 12 + travel ** 2 * 112
  return { transform: `translate(${x} ${y}) scale(${1 - travel * 0.45})`, opacity: travel === 0 ? 0 : Math.min(1, travel * 8) * (1 - travel ** 6) }
}))
</script>

<template>
  <section class="wallet-success" :data-phase="phase" data-test="wallet-confirmation">
    <svg class="wallet-success__art" viewBox="0 0 240 208" aria-hidden="true">
      <g v-if="phase === 'coins' || phase === 'waiting'" class="wallet-success__wallet">
        <path d="M73 117V105a9 9 0 0 1 9-9h79v20" />
        <rect x="67" y="109" width="106" height="67" rx="14" />
        <path d="M150 132h26v23h-26a11.5 11.5 0 0 1 0-23Z" />
        <circle cx="153" cy="143.5" r="2" fill="currentColor" stroke="none" />
      </g>
      <g v-if="phase === 'coins'" class="wallet-success__coins">
        <g v-for="(coin, index) in coins" :key="index" :transform="coin.transform" :opacity="coin.opacity">
          <circle r="10" /><path d="M-3-4h6M0-4v8M-3 4h6" />
        </g>
      </g>
      <g v-if="phase === 'check' || phase === 'complete'" class="wallet-success__check" :opacity="checkProgress">
        <circle cx="120" cy="104" r="43" />
        <path d="m99 104 15 15 28-30" pathLength="1" stroke-dasharray="1" :stroke-dashoffset="1 - checkProgress" />
      </g>
    </svg>
    <div class="wallet-success__receipt" role="status" aria-live="polite" aria-atomic="true">
      <p class="wallet-success__phase" :data-phase="detected ? 'detected' : 'credited'">
        <span class="wallet-success__phase-dot" aria-hidden="true" />
        {{ phaseLabel }}
      </p>
      <h2>{{ t('cryptoPayment.confirmed') }}</h2>
      <p class="wallet-success__credit">{{ formatMoney(amount) }}</p>
      <p class="wallet-success__detail">{{ t('cryptoPayment.walletCredit') }}</p>
    </div>
    <slot />
    <UButton v-if="!hideDone" block color="primary" variant="solid" :label="t('cryptoPayment.done')" data-haptic="dismiss" @click="emit('done')" />
  </section>
</template>

<style scoped>
.wallet-success { display: grid; justify-items: center; gap: 1.75rem; padding-block: 0.5rem; text-align: center; }
.wallet-success__art { width: min(100%, 240px); height: 208px; color: var(--text-muted); }
.wallet-success__wallet { fill: var(--surface-raised); stroke: currentColor; stroke-width: 2; }
.wallet-success__coins { fill: var(--surface-raised); stroke: var(--accent); stroke-width: 2; }
.wallet-success__coins path { fill: none; stroke-linecap: round; }
.wallet-success__check { fill: none; stroke: var(--success); stroke-width: 3; stroke-linecap: round; stroke-linejoin: round; }
.wallet-success__check path { stroke-width: 4; }
.wallet-success__receipt { display: grid; gap: 0.5rem; }
.wallet-success__phase { display: inline-flex; align-items: center; justify-content: center; gap: 0.35rem; margin: 0; color: var(--text-muted); font-family: var(--font-mono); font-size: 0.75rem; letter-spacing: 0.06em; text-transform: uppercase; }
.wallet-success__phase[data-phase='credited'] { color: var(--success); }
.wallet-success__phase-dot { width: 0.38rem; height: 0.38rem; border-radius: 50%; background: var(--accent); }
.wallet-success__phase[data-phase='detected'] .wallet-success__phase-dot { animation: wallet-phase-pulse 1s ease-in-out infinite; }
.wallet-success__phase[data-phase='credited'] .wallet-success__phase-dot { background: var(--success); }
@keyframes wallet-phase-pulse { 0%, 100% { opacity: 0.35; transform: scale(0.85); } 50% { opacity: 1; transform: scale(1.1); } }
@media (prefers-reduced-motion: reduce) {
  .wallet-success__phase[data-phase='detected'] .wallet-success__phase-dot { animation: none; }
}
.wallet-success__receipt h2 { font-size: 1.25rem; font-weight: 600; letter-spacing: -0.025em; }
.wallet-success__credit { font-size: 1.7rem; font-weight: 600; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.wallet-success__detail { color: var(--text-muted); font-size: 0.85rem; }
</style>
