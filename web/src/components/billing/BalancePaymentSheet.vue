<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import type { CouponRedemption, FeaturePaymentMethod, FeaturePaymentOrder } from '@/api/features'
import BalancePaymentConfiguration from '@/components/billing/BalancePaymentConfiguration.vue'
import CryptoPaymentInstructions from '@/components/billing/CryptoPaymentInstructions.vue'
import WalletPaymentSuccess from '@/components/billing/WalletPaymentSuccess.vue'
import { usePaymentOrder } from '@/composables/usePaymentOrder'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useI18n } from '@/i18n'
import { formatDateTime, formatMoney } from '@/utils/format'

const props = defineProps<{
  methods: readonly FeaturePaymentMethod[]
  pendingOrder?: FeaturePaymentOrder | null
  reissueOrder?: FeaturePaymentOrder | null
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

function redeemed(receipt: CouponRedemption): void {
  if (!open.value) return
  couponRedemption.value = receipt
  if (couponCreditsWallet.value) confirmRedemption(receipt.id, receipt.replayed)
}

function closeSheet(): void {
  open.value = false
}

const showTelegramBack = computed(() => open.value)
useTelegramBackButton(showTelegramBack, closeSheet)

watch(open, (next, previous) => {
  if (next) void prepareOrder()
  else {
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
        v-if="!couponRedemption && paymentStep === 'channel' && (stage === 'configure' || stage === 'creating')"
        class="payment-sheet-header-back"
        color="neutral"
        variant="ghost"
        icon="i-ph-arrow-left"
        :aria-label="t('payment.backToProvider')"
        :disabled="stage === 'creating'"
        data-haptic="navigate"
        @click="paymentStep = 'provider'"
      />
    </template>

    <template #body>
      <template v-if="!couponRedemption && (stage === 'configure' || stage === 'creating')">
        <BalancePaymentConfiguration
          v-model:amount="amount"
          v-model:step="paymentStep"
          :methods="methods"
          :selected-method-id="selectedMethodId"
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
        <CryptoPaymentInstructions
          v-if="order.provider === 'bepusdt' || order.provider === 'builtin_usdt'"
          :order="order"
          :stage="stage"
          :qr-data-url="qrDataUrl"
          :error="error"
          :can-recreate="canRecreate"
          @cancel="cancelOrder"
          @recreate="recreateOrder"
          @retry="retryOperation"
        />
        <template v-else>
          <div class="payment-amount">
            <span>{{ $t('payment.exactAmount') }}</span>
            <strong>{{ order.payableAmount }} {{ order.payableCurrency }}</strong>
            <small>{{ $t('payment.creditsAfter', { amount: formatMoney(order.txb) }) }}</small>
          </div>
          <div v-if="qrDataUrl" class="qr-frame"><img :src="qrDataUrl" :alt="$t('payment.qrAlt')" width="260" height="260" /></div>
          <p class="payment-expiry">{{ $t('payment.expires', { date: formatDateTime(order.expiresAt) }) }}</p>
          <UButton v-if="order.paymentUrl" block color="neutral" variant="outline" trailing-icon="i-ph-arrow-square-out" :label="$t('payment.openPage')" data-haptic="open" @click="openPaymentTarget" />
          <div class="payment-waiting" role="status"><span class="payment-waiting__pulse" />{{ stage === 'cancelling' ? $t('payment.cancelling') : $t('payment.waiting') }}</div>
          <UButton v-if="stage === 'cancelling' && error" block color="neutral" variant="outline" icon="i-ph-arrows-clockwise" :label="$t('operations.checkStatus')" data-haptic="retry" @click="retryOperation" />
          <UButton block color="error" variant="ghost" :disabled="stage === 'cancelling'" :label="$t('payment.cancelOrder')" data-haptic="destructive" @click="cancelOrder" />
          <p class="field-hint">{{ $t('payment.callbackHint') }}</p>
          <UAlert v-if="error" color="error" variant="soft" :description="error" />
        </template>
      </template>

      <WalletPaymentSuccess
        v-else-if="couponRedemption && couponCreditsWallet" :amount="{ currency: 'TXB', minor: couponRedemption.balanceDeltaMinor, display: '' }"
        :phase="confirmationPhase" :progress="confirmationProgress" kind="credit" @done="closeSheet"
      >
        <small>{{ $t('payment.balanceAfter', { amount: formatMoney({ currency: 'TXB', minor: couponRedemption.balanceAfterMinor, display: '' }) }) }}</small>
      </WalletPaymentSuccess>
      <div v-else-if="couponRedemption" class="payment-success" role="status">
        <h2>{{ $t('payment.couponApplied') }}</h2>
        <UButton block :label="$t('common.close')" @click="closeSheet" />
      </div>
      <div v-else-if="stage === 'cancelled'" class="payment-success payment-success--cancelled" role="status">
        <UIcon name="i-ph-x-circle-fill" class="payment-success__error-icon" aria-hidden="true" />
        <h2>{{ $t('payment.cancelled') }}</h2>
        <p>{{ $t('payment.cancelledClose') }}</p>
        <UAlert v-if="error" color="warning" variant="soft" :description="error" />
      </div>
      <div v-else-if="stage === 'review'" class="payment-success payment-success--cancelled" role="status">
        <UIcon name="i-ph-warning-circle-fill" class="payment-success__error-icon" aria-hidden="true" />
        <h2>{{ $t('payment.reviewTitle') }}</h2>
        <p>{{ $t('payment.reviewDescription') }}</p>
        <UAlert v-if="error" color="warning" variant="soft" :description="error" />
        <UButton block color="neutral" variant="outline" :label="$t('common.close')" data-haptic="dismiss" @click="closeSheet" />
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
.payment-success__error-icon { width: 5rem; height: 5rem; color: var(--danger); font-size: 5rem; }
</style>
