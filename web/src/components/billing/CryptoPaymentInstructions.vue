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
      <span class="crypto-countdown__label">
        <UIcon :name="countdown.expired.value ? 'i-ph-clock-countdown' : 'i-ph-timer'" aria-hidden="true" />
        {{ countdown.expired.value ? t('cryptoPayment.expired') : t('cryptoPayment.timeRemaining') }}
      </span>
      <time :datetime="order.expiresAt">{{ countdown.countdown.value }}</time>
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
      :disabled="stage === 'cancelling'"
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
.crypto-countdown { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; padding: 0.68rem 0.85rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.crypto-countdown__label { display: inline-flex; align-items: center; gap: 0.4rem; color: var(--text-muted); font-size: 0.76rem; }
.crypto-countdown time { font-family: var(--font-mono); font-size: 0.92rem; font-weight: 600; font-variant-numeric: tabular-nums; }
.crypto-countdown--urgent { border-color: color-mix(in srgb, var(--warning) 44%, var(--line)); background: color-mix(in srgb, var(--warning) 8%, var(--surface-raised)); }
.crypto-countdown--urgent .crypto-countdown__label,
.crypto-countdown--urgent time { color: var(--warning); }
.crypto-countdown--expired { border-color: color-mix(in srgb, var(--danger) 40%, var(--line)); background: color-mix(in srgb, var(--danger) 7%, var(--surface-raised)); }
.crypto-instructions__hint { margin: 0; text-align: center; }
@media (prefers-reduced-motion: no-preference) {
  .crypto-instructions { animation: crypto-enter 280ms var(--ease-out) both; }
  .crypto-countdown--urgent time { animation: crypto-urgent-pulse 1.5s ease-in-out infinite; }
}
@keyframes crypto-enter { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: none; } }
@keyframes crypto-urgent-pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.62; } }
</style>
