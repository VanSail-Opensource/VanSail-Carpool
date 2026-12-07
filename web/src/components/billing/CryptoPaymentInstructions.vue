<script setup lang="ts">
import { computed } from 'vue'
import type { FeaturePaymentOrder } from '@/api/features'
import type { PaymentStage } from '@/composables/usePaymentOrder'
import { usePaymentCountdown } from '@/composables/usePaymentCountdown'
import { useI18n } from '@/i18n'
import CryptoPaymentTransfer from './CryptoPaymentTransfer.vue'
import StablecoinWatch from './StablecoinWatch.vue'

const props = defineProps<{
  order: FeaturePaymentOrder
  stage: PaymentStage
  qrDataUrl: string | null
  error: string | null
  canRecreate: boolean
}>()
const emit = defineEmits<{ cancel: []; recreate: []; retry: [] }>()
const { t } = useI18n()
const countdown = usePaymentCountdown(() => props.order.expiresAt)
const urgent = computed(() => !countdown.expired.value && countdown.remainingSeconds.value > 0 && countdown.remainingSeconds.value <= 120)
const windowSeconds = computed(() => {
  const start = Date.parse(props.order.createdAt)
  const end = Date.parse(props.order.expiresAt)
  if (Number.isFinite(start) && Number.isFinite(end) && end > start) return Math.max(60, Math.round((end - start) / 1000))
  return 900
})
const remainingPercent = computed(() => {
  if (countdown.expired.value) return 0
  return Math.max(0, Math.min(100, Math.round((countdown.remainingSeconds.value / windowSeconds.value) * 100)))
})
</script>

<template>
  <div class="crypto-instructions">
    <CryptoPaymentTransfer :order="order" :qr-data-url="qrDataUrl" :expired="countdown.expired.value" />

    <div
      class="crypto-countdown"
      :class="{
        'crypto-countdown--urgent': urgent,
        'crypto-countdown--expired': countdown.expired.value,
      }"
      role="timer"
    >
      <div class="crypto-countdown__row">
        <span class="crypto-countdown__label">
          <UIcon :name="countdown.expired.value ? 'i-ph-clock-countdown' : 'i-ph-timer'" aria-hidden="true" />
          {{ countdown.expired.value ? t('cryptoPayment.expired') : t('cryptoPayment.timeRemaining') }}
        </span>
        <time :datetime="order.expiresAt">{{ countdown.countdown.value }}</time>
      </div>
      <div class="crypto-countdown__track" aria-hidden="true">
        <span class="crypto-countdown__fill" :style="{ width: `${remainingPercent}%` }" />
      </div>
    </div>

    <UAlert
      v-if="countdown.expired.value"
      color="warning"
      variant="soft"
      icon="i-ph-clock-countdown"
      :title="t('cryptoPayment.expiredTitle')"
      :description="t('cryptoPayment.expiredDescription')"
    />
    <UButton
      v-if="countdown.expired.value && canRecreate"
      block
      color="primary"
      variant="solid"
      icon="i-ph-arrows-clockwise"
      :label="t('cryptoPayment.recreate')"
      :disabled="stage !== 'pending'"
      :loading="stage === 'creating'"
      data-haptic="confirm"
      @click="emit('recreate')"
    />
    <StablecoinWatch v-else-if="!countdown.expired.value" :cancelling="stage === 'cancelling'" />
    <UButton
      v-if="stage === 'cancelling' && error"
      block
      color="neutral"
      variant="outline"
      icon="i-ph-arrows-clockwise"
      :label="t('operations.checkStatus')"
      data-haptic="retry"
      @click="emit('retry')"
    />
    <UButton
      block
      color="error"
      variant="ghost"
      icon="i-ph-x-circle"
      :disabled="stage === 'cancelling' || stage === 'creating'"
      :label="t('payment.cancelOrder')"
      data-haptic="destructive"
      @click="emit('cancel')"
    />
    <p class="field-hint crypto-instructions__hint">{{ t(order.provider === 'builtin_usdt' ? 'cryptoPayment.builtinHint' : 'payment.callbackHint') }}</p>
    <UAlert v-if="error" color="error" variant="soft" :description="error" />
  </div>
</template>

<style scoped>
.crypto-instructions { display: grid; gap: 0.8rem; min-width: 0; }
.crypto-countdown { display: grid; gap: 0.5rem; padding: 0.72rem 0.9rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.crypto-countdown__row { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; }
.crypto-countdown__label { display: inline-flex; align-items: center; gap: 0.4rem; color: var(--text-muted); font-size: 0.78rem; }
.crypto-countdown time { font-family: var(--font-mono); font-size: 0.95rem; font-weight: 600; font-variant-numeric: tabular-nums; color: var(--text-strong); }
.crypto-countdown__track { height: 4px; border-radius: 999px; background: var(--line); overflow: hidden; }
.crypto-countdown__fill { display: block; height: 100%; border-radius: 999px; background: var(--accent); transition: width 450ms linear, background-color 200ms var(--ease-out); }
.crypto-countdown--urgent { border-color: color-mix(in srgb, var(--warning) 44%, var(--line)); background: color-mix(in srgb, var(--warning) 8%, var(--surface-raised)); }
.crypto-countdown--urgent .crypto-countdown__label,
.crypto-countdown--urgent time { color: var(--warning); }
.crypto-countdown--urgent .crypto-countdown__fill { background: var(--warning); }
.crypto-countdown--expired { border-color: color-mix(in srgb, var(--danger) 40%, var(--line)); background: color-mix(in srgb, var(--danger) 7%, var(--surface-raised)); }
.crypto-countdown--expired .crypto-countdown__label,
.crypto-countdown--expired time { color: var(--danger); }
.crypto-countdown--expired .crypto-countdown__fill { background: var(--danger); }
.crypto-instructions__hint { margin: 0; text-align: center; }
@media (prefers-reduced-motion: no-preference) {
  .crypto-instructions { animation: crypto-enter 240ms var(--ease-out) both; }
}
@keyframes crypto-enter { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: none; } }
</style>
