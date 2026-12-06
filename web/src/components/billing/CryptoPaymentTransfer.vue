<script setup lang="ts">
import { computed, watch } from 'vue'
import type { FeaturePaymentOrder } from '@/api/features'
import { useClipboard } from '@/composables/useClipboard'
import { useI18n } from '@/i18n'
import { formatMoney } from '@/utils/format'
import { paymentChannelLabel, paymentCurrencyLogo } from './paymentOptions'

const props = defineProps<{ order: FeaturePaymentOrder; qrDataUrl: string | null; expired?: boolean }>()
const { t } = useI18n()
const clipboard = useClipboard()
const amountClipboard = useClipboard()
const currencyLogo = computed(() => props.order.actualCryptoCurrency === 'USDT' || props.order.actualCryptoCurrency === 'USDC'
  ? paymentCurrencyLogo(props.order.actualCryptoCurrency) : undefined)
watch(() => [props.order.id, props.order.receivingAddress], clipboard.reset, { flush: 'sync' })
watch(() => [props.order.id, props.order.actualCryptoAmount, props.order.actualCryptoCurrency], amountClipboard.reset, { flush: 'sync' })
</script>

<template>
  <section class="crypto-transfer" :aria-label="t('cryptoPayment.transferDetails')">
    <div class="crypto-transfer__top">
      <div class="crypto-transfer__network">
        <img v-if="currencyLogo" :src="currencyLogo" alt="" width="20" height="20" />
        <strong>{{ paymentChannelLabel(order.providerRail, order.providerRail) }}</strong>
      </div>
      <span class="crypto-transfer__credits">{{ t('payment.creditsAfter', { amount: formatMoney(order.txb) }) }}</span>
    </div>
    <div
      class="crypto-transfer__amount payment-amount"
      :class="{ 'crypto-transfer__amount--copied': amountClipboard.copied.value }"
    >
      <div class="crypto-transfer__amount-head">
        <span>{{ t('payment.exactAmount') }}</span>
        <UButton
          color="neutral"
          variant="soft"
          size="xs"
          :disabled="!order.actualCryptoAmount"
          :icon="amountClipboard.copied.value ? 'i-ph-check-bold' : 'i-ph-copy'"
          :label="amountClipboard.copied.value ? t('common.copied') : t('cryptoPayment.copyAmount')"
          data-haptic="copy"
          @click="order.actualCryptoAmount && amountClipboard.copy(order.actualCryptoAmount)"
        />
      </div>
      <strong>{{ order.actualCryptoAmount }} <span>{{ order.actualCryptoCurrency }}</span></strong>
    </div>
    <div v-if="order.receivingAddress" class="crypto-transfer__destination">
      <div
        class="qr-frame crypto-transfer__qr"
        :class="{ 'crypto-transfer__qr--ready': Boolean(qrDataUrl) && !expired }"
        :aria-busy="!qrDataUrl"
      >
        <img v-if="qrDataUrl" class="crypto-transfer__qr-img" :src="qrDataUrl" :alt="t('payment.qrAlt')" width="188" height="188" />
        <USkeleton v-else class="crypto-instructions__qr-skeleton" />
      </div>
      <div
        class="crypto-transfer__address payment-address payment-address--copy"
        :class="{ 'crypto-transfer__address--copied': clipboard.copied.value }"
      >
        <span>{{ t('payment.receivingAddress') }}</span>
        <code>{{ order.receivingAddress }}</code>
        <UButton
          class="payment-address__copy-button" color="neutral" variant="ghost"
          :icon="clipboard.copied.value ? 'i-ph-check-bold' : 'i-ph-copy'"
          :aria-label="clipboard.copied.value ? t('common.copied') : t('cryptoPayment.copyAddress')"
          data-haptic="copy" @click="order.receivingAddress && clipboard.copy(order.receivingAddress)"
        />
      </div>
    </div>
    <div class="crypto-transfer__notice">
      <UIcon name="i-ph-info" aria-hidden="true" />
      <div>
        <p>{{ t('cryptoPayment.networkHint') }}</p>
        <p v-if="order.provider === 'builtin_usdt'">{{ t('cryptoPayment.gasFeeHint') }}</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.crypto-transfer { display: grid; gap: 0.85rem; min-width: 0; }
.crypto-transfer__top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.5rem; }
.crypto-transfer__network { display: inline-flex; align-items: center; gap: 0.45rem; padding: 0.3rem 0.65rem 0.3rem 0.4rem; border: 1px solid var(--line); border-radius: 999px; background: var(--surface-raised); font-size: 0.76rem; }
.crypto-transfer__network strong { font-weight: 600; color: var(--text-strong); }
.crypto-transfer__credits { color: var(--text-muted); font-size: 0.74rem; }
.crypto-transfer__amount { display: grid; justify-items: stretch; gap: 0.35rem; margin: 0; padding: 0.85rem 0.95rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); min-width: 0; text-align: left; transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.crypto-transfer__amount--copied { border-color: var(--accent-line); background: color-mix(in srgb, var(--accent-soft) 50%, var(--surface-raised)); }
.crypto-transfer__amount-head { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
.crypto-transfer__amount-head > span { color: var(--text-muted); font-size: 0.72rem; }
.crypto-transfer__amount > strong { margin: 0; font-family: var(--font-mono); font-size: clamp(1.45rem, 5vw, 2rem); font-weight: 600; letter-spacing: -0.03em; overflow-wrap: anywhere; max-width: 100%; font-variant-numeric: tabular-nums; line-height: 1.15; }
.crypto-transfer__amount > strong > span { color: var(--text-muted); font-size: 0.52em; font-family: var(--font-sans); letter-spacing: 0; }
.crypto-transfer__destination { display: grid; gap: 0.8rem; min-width: 0; }
.crypto-transfer__qr { position: relative; overflow: hidden; width: min(100%, 184px); aspect-ratio: 1; margin: 0 auto; padding: 0.55rem; border-radius: 12px; display: grid; place-items: center; }
.crypto-transfer__qr-img { width: 100%; height: 100%; display: block; border-radius: 6px; }
.crypto-transfer__address { padding: 0.75rem 0.85rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.crypto-transfer__address--copied { border-color: var(--accent-line); background: color-mix(in srgb, var(--accent-soft) 45%, var(--surface-raised)); }
.crypto-transfer__address code { color: var(--text); font-size: 0.75rem; line-height: 1.55; }
.crypto-transfer__notice { display: flex; align-items: flex-start; gap: 0.5rem; padding: 0.65rem 0.75rem; border-radius: var(--radius-control); background: color-mix(in srgb, var(--surface-raised) 55%, transparent); color: var(--text-muted); font-size: 0.72rem; line-height: 1.5; }
.crypto-transfer__notice > span { flex: 0 0 auto; width: 0.95rem; height: 0.95rem; margin-top: 0.14rem; }
.crypto-transfer__notice p + p { margin-top: 0.25rem; }
@media (min-width: 480px) {
  .crypto-transfer__destination { grid-template-columns: auto minmax(0, 1fr); align-items: stretch; }
  .crypto-transfer__qr { width: 148px; margin: 0; align-self: center; }
  .crypto-transfer__address { display: grid; align-content: center; }
}
@media (prefers-reduced-motion: no-preference) {
  .crypto-transfer__qr-img { animation: crypto-qr-reveal 260ms var(--ease-out) both; }
  .crypto-transfer__qr--ready::after { content: ''; position: absolute; inset: 0 -20% auto; height: 2px; background: linear-gradient(90deg, transparent, var(--accent), transparent); opacity: 0.55; pointer-events: none; animation: crypto-qr-scan 3s ease-in-out infinite; }
}
@keyframes crypto-qr-reveal { from { opacity: 0; transform: scale(0.94); } to { opacity: 1; transform: scale(1); } }
@keyframes crypto-qr-scan { 0%, 100% { transform: translateY(10px); opacity: 0; } 20%, 80% { opacity: 0.55; } 50% { transform: translateY(132px); } }
</style>
