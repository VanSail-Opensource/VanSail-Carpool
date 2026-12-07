<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import type { CouponRedemption, FeaturePaymentMethod, FeaturePaymentOrder } from '@/api/features'
import type { Money } from '@/api/types'
import BalancePaymentConfiguration from '@/components/billing/BalancePaymentConfiguration.vue'
import CryptoPaymentInstructions from '@/components/billing/CryptoPaymentInstructions.vue'
import WalletPaymentSuccess from '@/components/billing/WalletPaymentSuccess.vue'
import { usePaymentOrder } from '@/composables/usePaymentOrder'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'
import { useI18n } from '@/i18n'
import { formatDateTime, formatMoney } from '@/utils/format'
import { hideTelegramKeyboard } from '@/utils/telegramCapabilities'

const props = defineProps<{
  methods: readonly FeaturePaymentMethod[]
  pendingOrder?: FeaturePaymentOrder | null
  reissueOrder?: FeaturePaymentOrder | null
  currentBalance?: Money | null
  minimumMinor?: string
  maximumMinor?: string
}>()
const emit = defineEmits<{ paid: [] }>()
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()

const methods = computed(() => props.methods)
const externalMethods = computed(() => methods.value.filter((method) => method.mode === 'order'))
const couponRedemption = shallowRef<CouponRedemption | null>(null)
const couponCreditsWallet = computed(() => Number(couponRedemption.value?.balanceDeltaMinor) > 0)
const paymentStep = shallowRef<'provider' | 'channel'>('provider')

const {
  amount,
  selectedMethodId,
  stage,
  order,
  qrDataUrl,
  error,
  canReissue,
  canRecreate,
  amountMinor,
  amountValid,
  canCreate,
  reset,
  hydrateReissueOrder,
  hydratePendingOrder,
  chooseMethod,
  createOrder,
  cancelOrder,
  recreateOrder,
  retryOperation,
  openPaymentTarget,
  suspend,
  confirmationPhase,
  confirmationProgress,
  finishConfirmation,
  confirmRedemption,
} = usePaymentOrder({
  onPaid: () => {
    open.value = false
    emit('paid')
  },
  minimumMinor: () => props.minimumMinor ?? '100',
  maximumMinor: () => props.maximumMinor ?? '10000000000',
})

const isCryptoOrder = computed(() => order.value?.provider === 'bepusdt' || order.value?.provider === 'builtin_usdt')
const showCryptoInstructions = computed(() => Boolean(order.value && isCryptoOrder.value && (stage.value === 'pending' || stage.value === 'cancelling' || stage.value === 'creating')))
const showProgressBar = computed(() => !couponRedemption.value && ['configure', 'creating', 'pending', 'cancelling'].includes(stage.value))
const activeStepIndex = computed(() => {
  if (stage.value === 'pending' || stage.value === 'cancelling' || showCryptoInstructions.value) return 2
  return paymentStep.value === 'channel' ? 1 : 0
})
const progressSteps = computed(() => [
  { key: 'method', label: t('cryptoPayment.steps.method') },
  { key: 'amount', label: t('cryptoPayment.steps.amount') },
  { key: 'pay', label: t('cryptoPayment.steps.pay') },
])

const description = computed(() => {
  if (couponRedemption.value) return t('payment.couponApplied')
  if (stage.value === 'paid') return t('cryptoPayment.walletCredit')
  if (stage.value === 'configure') return t('payment.configureHint')
  if (stage.value === 'cancelled') return t('payment.cancelledHint')
  return t('payment.providerHint')
})

let preparation = 0
async function prepareOrder(): Promise<void> {
  const ticket = ++preparation
  couponRedemption.value = null
  paymentStep.value = 'provider'
  reset(externalMethods.value)
  if (props.pendingOrder && await hydratePendingOrder(props.pendingOrder, externalMethods.value)) return
  if (ticket !== preparation || !open.value) return
  if (props.reissueOrder) hydrateReissueOrder(props.reissueOrder, externalMethods.value)
}

function restartFlow(): void {
  hideTelegramKeyboard()
  couponRedemption.value = null
  paymentStep.value = 'provider'
  reset(externalMethods.value)
}

function redeemed(receipt: CouponRedemption): void {
  if (!open.value) return
  hideTelegramKeyboard()
  couponRedemption.value = receipt
  if (couponCreditsWallet.value) confirmRedemption(receipt.id, receipt.replayed)
}

function backToProvider(): void {
  hideTelegramKeyboard()
  paymentStep.value = 'provider'
}

function closeSheet(): void {
  hideTelegramKeyboard()
  open.value = false
}

function handleTelegramBack(): void {
  if (!couponRedemption.value && paymentStep.value === 'channel' && stage.value === 'configure') {
    backToProvider()
    return
  }
  closeSheet()
}

const showTelegramBack = computed(() => open.value && !['creating', 'cancelling'].includes(stage.value))
useTelegramBackButton(showTelegramBack, handleTelegramBack)
useTelegramVerticalSwipeLock(computed(() => open.value))

watch(paymentStep, () => { hideTelegramKeyboard() })
watch(open, (next, previous) => {
  if (next) void prepareOrder()
  else {
    hideTelegramKeyboard()
    preparation++
    finishConfirmation()
    suspend()
    if (previous && couponRedemption.value) emit('paid')
  }
}, { immediate: true })
onScopeDispose(() => { preparation++ })
</script>

<template>
  <UModal
    v-model:open="open"
    :title="$t('payment.addTxb')"
    :description="description"
    :dismissible="!['creating', 'pending', 'cancelling'].includes(stage)"
    :close="{ 'data-haptic': 'dismiss' }"
  >
    <template #actions>
      <UButton
        v-if="!couponRedemption && paymentStep === 'channel' && (stage === 'configure' || (stage === 'creating' && !showCryptoInstructions))"
        class="payment-sheet-header-back"
        color="neutral"
        variant="ghost"
        icon="i-ph-arrow-left"
        :aria-label="t('payment.backToProvider')"
        :disabled="stage === 'creating'"
        data-haptic="navigate"
        @click="backToProvider"
      />
    </template>

    <template #body>
      <ol v-if="showProgressBar" class="payment-stepper" :aria-label="t('cryptoPayment.steps.label')">
        <li
          v-for="(item, index) in progressSteps"
          :key="item.key"
          class="payment-stepper__item"
          :class="{
            'payment-stepper__item--done': index < activeStepIndex,
            'payment-stepper__item--active': index === activeStepIndex,
          }"
          :aria-current="index === activeStepIndex ? 'step' : undefined"
        >
          <span class="payment-stepper__bar" aria-hidden="true" />
          <span class="payment-stepper__label">{{ item.label }}</span>
        </li>
      </ol>

      <template v-if="showCryptoInstructions && order">
        <CryptoPaymentInstructions
          :order="order"
          :stage="stage"
          :qr-data-url="qrDataUrl"
          :error="error"
          :can-recreate="canRecreate"
          @cancel="cancelOrder"
          @recreate="recreateOrder"
          @retry="retryOperation"
        />
      </template>

      <template v-else-if="!couponRedemption && (stage === 'configure' || stage === 'creating')">
        <BalancePaymentConfiguration
          v-model:amount="amount"
          v-model:step="paymentStep"
          :methods="methods"
          :selected-method-id="selectedMethodId"
          :current-balance="currentBalance"
          :stage="stage"
          :error="error"
          :amount-minor="amountMinor"
          :amount-valid="amountValid"
          :can-create="canCreate"
          :can-reissue="canReissue"
          :minimum-minor="minimumMinor ?? '100'"
          :maximum-minor="maximumMinor ?? '10000000000'"
          @choose-method="chooseMethod"
          @create-order="createOrder"
          @retry-operation="retryOperation"
          @coupon-redeemed="redeemed"
        />
      </template>

      <template v-else-if="(stage === 'pending' || stage === 'cancelling') && order">
        <div class="fiat-pending">
          <div class="fiat-pending__hero payment-amount">
            <span class="fiat-pending__badge"><UIcon :name="order.provider === 'stars' ? 'i-ph-telegram-logo' : 'i-ph-credit-card'" aria-hidden="true" />{{ $t('payment.exactAmount') }}</span>
            <strong>{{ order.payableAmount }} {{ order.payableCurrency }}</strong>
            <small>{{ $t('payment.creditsAfter', { amount: formatMoney(order.txb) }) }}</small>
          </div>
          <div v-if="qrDataUrl" class="qr-frame"><img :src="qrDataUrl" :alt="$t('payment.qrAlt')" width="260" height="260" /></div>
          <p class="payment-expiry">{{ $t('payment.expires', { date: formatDateTime(order.expiresAt) }) }}</p>
          <UButton v-if="order.paymentUrl" block color="primary" variant="solid" trailing-icon="i-ph-arrow-square-out" :label="$t('payment.openPage')" data-haptic="open" @click="openPaymentTarget" />
          <div class="payment-waiting" role="status"><span class="payment-waiting__pulse" />{{ stage === 'cancelling' ? $t('payment.cancelling') : $t('payment.waiting') }}</div>
          <UButton v-if="stage === 'cancelling' && error" block color="neutral" variant="outline" icon="i-ph-arrows-clockwise" :label="$t('operations.checkStatus')" data-haptic="retry" @click="retryOperation" />
          <UButton block color="error" variant="ghost" :disabled="stage === 'cancelling'" :label="$t('payment.cancelOrder')" data-haptic="destructive" @click="cancelOrder" />
          <p class="field-hint">{{ $t('payment.callbackHint') }}</p>
          <UAlert v-if="error" color="error" variant="soft" :description="error" />
        </div>
      </template>

      <WalletPaymentSuccess
        v-else-if="couponRedemption && couponCreditsWallet" :amount="{ currency: 'TXB', minor: couponRedemption.balanceDeltaMinor, display: '' }"
        :phase="confirmationPhase" :progress="confirmationProgress" kind="credit" @done="closeSheet"
      >
        <small>{{ $t('payment.balanceAfter', { amount: formatMoney({ currency: 'TXB', minor: couponRedemption.balanceAfterMinor, display: '' }) }) }}</small>
      </WalletPaymentSuccess>
      <div v-else-if="couponRedemption" class="payment-success" role="status">
        <h2>{{ $t('payment.couponApplied') }}</h2>
        <UButton block color="primary" variant="solid" :label="$t('common.close')" data-haptic="dismiss" @click="closeSheet" />
      </div>
      <div v-else-if="stage === 'cancelled'" class="payment-success payment-success--cancelled" role="status">
        <span class="payment-terminal-icon payment-terminal-icon--cancelled" aria-hidden="true">
          <UIcon name="i-ph-x-circle-fill" />
        </span>
        <h2>{{ $t('payment.cancelled') }}</h2>
        <p>{{ $t('payment.cancelledClose') }}</p>
        <UAlert v-if="error" color="warning" variant="soft" :description="error" />
        <div class="payment-terminal-actions">
          <UButton block color="primary" variant="solid" :label="$t('cryptoPayment.tryAnotherMethod')" data-haptic="retry" @click="restartFlow" />
          <UButton block color="neutral" variant="soft" :label="$t('common.close')" data-haptic="dismiss" @click="closeSheet" />
        </div>
      </div>
      <div v-else-if="stage === 'review'" class="payment-success payment-success--cancelled" role="status">
        <span class="payment-terminal-icon payment-terminal-icon--review" aria-hidden="true">
          <UIcon name="i-ph-warning-circle-fill" />
        </span>
        <h2>{{ $t('payment.reviewTitle') }}</h2>
        <p>{{ $t('payment.reviewDescription') }}</p>
        <UAlert v-if="error" color="warning" variant="soft" :description="error" />
        <div class="payment-terminal-actions">
          <UButton block color="neutral" variant="outline" :label="$t('common.close')" data-haptic="dismiss" @click="closeSheet" />
        </div>
      </div>
      <WalletPaymentSuccess
        v-else-if="stage === 'paid' && order"
        :amount="order.txb" :phase="confirmationPhase" :progress="confirmationProgress" @done="closeSheet"
      />
    </template>
  </UModal>
</template>

<style scoped>
.payment-sheet-header-back { order: -1; margin-inline-start: -0.65rem; }
.payment-stepper { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 0.45rem; list-style: none; margin: 0 0 0.9rem; padding: 0; }
.payment-stepper__item { display: grid; gap: 0.28rem; }
.payment-stepper__bar { height: 3px; border-radius: 999px; background: var(--line); transition: background-color 200ms var(--ease-out); }
.payment-stepper__item--done .payment-stepper__bar { background: color-mix(in srgb, var(--accent) 55%, var(--line)); }
.payment-stepper__item--active .payment-stepper__bar { background: var(--accent); }
.payment-stepper__label { font-size: 0.75rem; font-weight: 500; color: var(--text-faint); text-align: center; }
.payment-stepper__item--active .payment-stepper__label { color: var(--text-strong); font-weight: 600; }
.payment-stepper__item--done .payment-stepper__label { color: var(--text-muted); }
.fiat-pending { display: grid; gap: 0.75rem; }
.fiat-pending__hero { margin: 0; padding: 1rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--surface-raised); }
.fiat-pending__badge { display: inline-flex; align-items: center; gap: 0.35rem; color: var(--text-muted); font-size: 0.78rem; font-weight: 600; }
.payment-success--cancelled { display: grid; justify-items: center; gap: 0.65rem; padding: 1rem 0.5rem 0.25rem; text-align: center; }
.payment-success--cancelled h2 { margin: 0; font-size: 1.15rem; font-weight: 650; color: var(--text-strong); }
.payment-success--cancelled p { margin: 0; max-width: 30ch; font-size: 0.85rem; color: var(--text-muted); line-height: 1.5; }
.payment-terminal-icon { display: grid; place-items: center; width: 3.5rem; height: 3.5rem; border-radius: 999px; font-size: 2rem; }
.payment-terminal-icon--cancelled { background: var(--danger-soft); color: var(--danger); }
.payment-terminal-icon--review { background: var(--warning-soft); color: var(--warning); }
.payment-terminal-actions { display: grid; gap: 0.5rem; width: 100%; margin-top: 0.5rem; }
</style>
