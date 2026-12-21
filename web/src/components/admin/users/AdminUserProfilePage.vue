<script setup lang="ts">
import { computed, shallowRef, toRef, watch } from 'vue'

import { useRoute, useRouter } from 'vue-router'
import { adminUserName } from './adminUserFormat'
import UserPricingAnalysis from '../pricing/UserPricingAnalysis.vue'
import { usdtApi } from '@/api/usdt'
import AdminPaymentCreditDialog from './AdminPaymentCreditDialog.vue'
import { adminOperationsApi, type AdminEntitlement, type AdminEntitlementCreateRequest, type AdminEntitlementRefundRequest, type AdminUserDetail, type CourtesyCredit, type EntitlementEditRequest, type OperationReceipt, type OperationResolution } from '@/api/adminOperations'
import InlineNotice from '@/components/common/InlineNotice.vue'
import ConnectionUnblockDialog from './AdminIPUnblockDialog.vue'
import { useOperationReceipt } from '@/composables/useOperationReceipt'
import { useI18n } from '@/i18n'
import { formatMoney } from '@/utils/format'
import AdminReasonDialog from '../AdminReasonDialog.vue'
import AdminEntitlementEditor from './AdminEntitlementEditor.vue'
import AdminEntitlementRefundDialog from './AdminEntitlementRefundDialog.vue'
import AdminManualEntitlementDialog from './AdminManualEntitlementDialog.vue'
import AdminOperationResolutionDialog from './AdminOperationResolutionDialog.vue'
import AdminUserEntitlements from './AdminUserEntitlements.vue'
import AdminUserHourly from './AdminUserHourly.vue'
import AdminUserAccountContext from './AdminUserAccountContext.vue'
import AdminUserCouponActions from './AdminUserCouponActions.vue'
import AdminUserMetrics from './AdminUserMetrics.vue'
import AdminUserBalanceAdjustment from './AdminUserBalanceAdjustment.vue'
import AdminUserHistory from './AdminUserHistory.vue'
import AdminUserIPBlocks from './AdminUserIPBlocks.vue'
import AdminUserOverview from './AdminUserOverview.vue'
import AdminUserPM from './AdminUserPM.vue'
import AdminUserProviderActions from './AdminUserProviderActions.vue'
import AdminUserAdvancedCard from './AdminUserAdvancedCard.vue'
import { useAdminUserProfile } from './useAdminUserProfile'

const props = defineProps<{ userId: string }>()
const emit = defineEmits<{ back: [] }>()
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const profile = useAdminUserProfile(toRef(props, 'userId'))
const tabs = computed(() => [
  { value: 'entitlements', slot: 'entitlements' as const, label: t('memberDirectory.access') },
  { value: 'pricing', slot: 'pricing' as const, label: t('userPrices.title') },
  { value: 'metrics', slot: 'metrics' as const, label: t('adminNative.title') },
  { value: 'history', slot: 'history' as const, label: t('memberDirectory.billing') },
  { value: 'support', slot: 'support' as const, label: t('memberDirectory.support') },
  { value: 'account', slot: 'account' as const, label: t('memberDirectory.account') },
])
const workspace = computed({
  get: () => tabs.value.find(tab => tab.value === route.query.workspace)?.value ?? 'entitlements',
  set: (value: string) => {
    if (tabs.value.some(tab => tab.value === value)) {
      void router.replace({ path: route.path, query: { ...route.query, workspace: value === 'entitlements' ? undefined : value }, hash: route.hash }).catch(() => undefined)
    }
  },
})
const editing = shallowRef<AdminEntitlement | null>(null)
const refunding = shallowRef<AdminEntitlement | null>(null)
const manualOpen = shallowRef(false)
const manualMessage = shallowRef<string | null>(null)
const refundingPayment = shallowRef<AdminUserDetail['payments'][number] | null>(null)
const creditingPayment = shallowRef<AdminUserDetail['payments'][number] | null>(null)
const paymentReason = shallowRef('')
const courtesyMessage = shallowRef<string | null>(null)
const queuedOperation = shallowRef<OperationReceipt | null>(null)
const resolving = shallowRef<OperationReceipt | null>(null)
const unblockingIP = shallowRef<AdminUserDetail['ipBlocks'][number] | null>(null)
const unblockOperation = useOperationReceipt()
const busy = computed(() => profile.busyAction.value !== null)
const dialogError = computed(() => profile.optionsError.value ?? profile.error.value)

async function openEditor(item: AdminEntitlement): Promise<void> {
  profile.clearActionError()
  editing.value = item
  await profile.loadOptions()
}

function openRefund(item: AdminEntitlement): void {
  profile.clearActionError()
  refunding.value = item
}

async function openManualGrant(): Promise<void> {
  profile.clearActionError()
  manualMessage.value = null
  manualOpen.value = true
  await profile.loadOptions()
}

async function createEntitlement(body: AdminEntitlementCreateRequest): Promise<void> {
  const ok = await profile.perform(
    'create-entitlement',
    key => adminOperationsApi.createEntitlement(props.userId, body, key),
    {
      intent: body,
      conflictKey: 'adminUserProfile.manualGrant.overlap',
      conflictCodeKeys: {
        ENTITLEMENT_OVERLAP: 'adminUserProfile.manualGrant.overlap',
        HOURLY_LEGACY_ACTIVE: 'adminUserProfile.manualGrant.hourlyConflict',
      },
    },
  )
  if (!ok) return
  manualOpen.value = false
  manualMessage.value = t('adminUserProfile.manualGrant.notice')
}

function openPaymentRefund(payment: AdminUserDetail['payments'][number]): void {
  profile.clearActionError()
  paymentReason.value = ''
  refundingPayment.value = payment
}

function openPaymentCredit(payment: AdminUserDetail['payments'][number]): void {
  profile.clearActionError()
  paymentReason.value = ''
  creditingPayment.value = payment
}

async function saveEntitlement(body: EntitlementEditRequest): Promise<void> {
  const item = editing.value
  if (!item) return
  const ok = await profile.perform(`edit:${item.id}`, (key) =>
    adminOperationsApi.editEntitlement(props.userId, item.id, body, key), { intent: body })
  if (ok) editing.value = null
}

async function refundEntitlement(body: AdminEntitlementRefundRequest): Promise<void> {
  const item = refunding.value
  if (!item) return
  let receipt: OperationReceipt | null = null
  const ok = await profile.perform(`refund:${item.id}`, async (key) => {
    receipt = await adminOperationsApi.refundEntitlement(props.userId, item.id, body, key)
    return receipt
  }, { intent: body })
  if (ok) queuedOperation.value = receipt
  if (ok) refunding.value = null
}

function queueOperation(receipt: OperationReceipt): void {
  queuedOperation.value = receipt
}

async function refundPayment(): Promise<void> {
  const payment = refundingPayment.value
  if (!payment) return
  const ok = await profile.perform(`refund-payment:${payment.id}`, (key) =>
    adminOperationsApi.refundPayment(payment.id, paymentReason.value, key), { intent: paymentReason.value })
  if (ok) refundingPayment.value = null
}

async function creditPayment(transferId: string, reason: string): Promise<void> {
  const payment = creditingPayment.value
  if (!payment) return
  if (transferId) {
    const ok = await profile.perform(`settle-payment:${payment.id}`, () => usdtApi.resolve(transferId, payment.id, reason))
    if (ok) { creditingPayment.value = null; courtesyMessage.value = t('adminUsdt.settled') }
    return
  }
  const credit = shallowRef<CourtesyCredit | null>(null)
  const ok = await profile.perform(`credit-payment:${payment.id}`, async () => {
    credit.value = await adminOperationsApi.creditPayment(payment.id, reason)
    return credit.value
  })
  const completedCredit = credit.value
  if (!ok || !completedCredit) return
  courtesyMessage.value = completedCredit.replayed
    ? t('adminUserProfile.courtesyCreditAlreadyRecorded')
    : t('adminUserProfile.courtesyCreditSuccess', { amount: formatMoney(completedCredit.txb) })
  creditingPayment.value = null
}

async function resolveOperation(payload: { resolution: OperationResolution; reason: string }): Promise<void> {
  const operation = resolving.value
  if (!operation) return
  const ok = await profile.perform(`resolve:${operation.id}`, (key) =>
    adminOperationsApi.resolveOperation(operation.id, payload.resolution, payload.reason, key), {
      intent: payload,
      conflictCodeKeys: { OPERATION_RECONCILIATION_REQUIRED: 'adminUserProfile.reconciliationRequired' },
    })
  if (ok) resolving.value = null
}

function refresh(): void {
  profile.clearActionError()
  manualMessage.value = null
  void profile.load(Boolean(profile.detail.value))
}

function openIPUnblock(block: AdminUserDetail['ipBlocks'][number]): void {
  profile.clearActionError()
  unblockOperation.reset()
  unblockingIP.value = block
}

async function unblockIP(): Promise<void> {
  const block = unblockingIP.value
  if (!block) return
  await profile.perform(`unblock-ip:${block.id}`, async (key) => {
    const receipt = await adminOperationsApi.unblockIP(props.userId, block.id, key)
    unblockOperation.track(receipt)
    return receipt
  })
}

watch(() => unblockOperation.receipt.value, (receipt) => {
  if (!receipt || !unblockOperation.terminal.value) return
  void profile.load(Boolean(profile.detail.value))
  if (receipt.status === 'succeeded') unblockingIP.value = null
})
</script>

<template>
  <section class="admin-panel admin-profile">
    <div class="admin-profile-toolbar">
      <UButton color="neutral" variant="ghost" icon="i-ph-arrow-left" :label="t('adminUserProfile.backToUsers')" @click="emit('back')" />
      <UButton color="neutral" variant="outline" icon="i-ph-arrow-clockwise" :label="t('common.refresh')" :loading="profile.loading.value || profile.refreshing.value" :disabled="busy" @click="refresh" />
    </div>
    <InlineNotice v-if="profile.conflict.value" tone="warning" :title="t('adminUserProfile.conflictTitle')">{{ t('adminUserProfile.conflict') }}</InlineNotice>
    <InlineNotice v-else-if="profile.error.value" tone="warning">
      {{ profile.error.value }}
      <span v-if="profile.loadError.value && profile.detail.value">{{ t('memberDirectory.stale') }}</span>
    </InlineNotice>
    <InlineNotice v-if="courtesyMessage" tone="success">{{ courtesyMessage }}</InlineNotice>
    <InlineNotice v-if="manualMessage" tone="success">{{ manualMessage }}</InlineNotice>
    <InlineNotice v-if="queuedOperation" tone="success">{{ t('adminUserProfile.operationQueued', { id: queuedOperation.id }) }}</InlineNotice>
    <div v-if="profile.loading.value" class="admin-loading" role="status">
      <span class="sr-only">{{ t('adminUserProfile.loading') }}</span>
      <USkeleton class="h-24" /><USkeleton class="h-48" /><USkeleton class="h-36" />
    </div>
    <template v-else-if="profile.detail.value">
      <AdminUserOverview :detail="profile.detail.value">
        <template #balance-action>
          <AdminUserBalanceAdjustment :user-id="userId" :member-name="adminUserName(profile.detail.value)" :balance="formatMoney(profile.detail.value.balance)" @changed="refresh" />
        </template>
      </AdminUserOverview>
      <UTabs v-model="workspace" :items="tabs" color="neutral" variant="link" class="min-w-0 w-full" :ui="{ list: 'overflow-x-auto', trigger: 'shrink-0' }">
        <template #entitlements><AdminUserEntitlements :items="profile.detail.value.entitlements" :busy="busy" @add="openManualGrant" @edit="openEditor" @refund="openRefund" /><AdminUserHourly :user-id="userId" /></template>
        <template #pricing>
          <UButton color="neutral" variant="outline" icon="i-ph-chart-line" :to="`/admin/users/${encodeURIComponent(userId)}/pricing`" :label="t('pricing.title')" />
          <UserPricingAnalysis :key="userId" :user-id="userId" />
        </template>
        <template #metrics><AdminUserMetrics :user-id="userId" /></template>
        <template #history><AdminUserHistory :detail="profile.detail.value" :busy="busy" @resolve="resolving = $event" @refund-payment="openPaymentRefund" @credit-payment="openPaymentCredit" /></template>
        <template #support>
          <AdminUserPM :conversation="profile.detail.value.pmConversation" @changed="profile.load(true)" />
          <AdminUserAccountContext :detail="profile.detail.value" />
        </template>
        <template #account>
          <div class="admin-workspace-grid">
            <AdminUserProviderActions :user-id="userId" :detail="profile.detail.value" @changed="refresh" @queued="queueOperation" />
            <AdminUserCouponActions :user-id="userId" :grants="profile.detail.value.couponWallet" @changed="refresh" />
            <AdminUserIPBlocks :items="profile.detail.value.ipBlocks" :busy="busy" @unblock="openIPUnblock" />
            <AdminUserAdvancedCard :user-id="userId" />
          </div>
        </template>
      </UTabs>
    </template>
    <div v-else class="empty-inline"><h3>{{ t('adminUserProfile.unavailable') }}</h3><UButton color="neutral" variant="outline" :label="t('common.tryAgain')" @click="refresh" /></div>

    <AdminEntitlementEditor :open="editing !== null" :item="editing" :combos="profile.options.value.combos" :squads="profile.options.value.squads" :busy="busy" :options-loading="profile.optionsLoading.value" :error="dialogError" @update:open="!$event && (editing = null)" @save="saveEntitlement" />
    <AdminManualEntitlementDialog :open="manualOpen" :combos="profile.options.value.combos" :squads="profile.options.value.squads" :busy="busy" :options-loading="profile.optionsLoading.value" :error="dialogError" @update:open="!$event && (manualOpen = false)" @save="createEntitlement" />
    <AdminEntitlementRefundDialog :open="refunding !== null" :item="refunding" :busy="busy" :error="profile.error.value" @update:open="!$event && (refunding = null)" @refund="refundEntitlement" />
    <AdminReasonDialog :open="refundingPayment !== null" v-model:reason="paymentReason" :title="t('adminUserProfile.refundPaymentTitle')" :description="t('adminUserProfile.refundPaymentHint')" :confirm-label="t('adminUserProfile.issueRefundPayment')" :busy="busy" :error="profile.error.value" danger @update:open="!$event && (refundingPayment = null)" @confirm="refundPayment" />
    <AdminPaymentCreditDialog :payment="creditingPayment" :busy="busy" :error="profile.error.value" @close="creditingPayment = null" @confirm="creditPayment" />
    <AdminOperationResolutionDialog :open="resolving !== null" :operation="resolving" :busy="busy" :error="profile.error.value" @update:open="!$event && (resolving = null)" @resolve="resolveOperation" />
    <ConnectionUnblockDialog :open="unblockingIP !== null" :block="unblockingIP" :receipt="unblockOperation.receipt.value" :busy="profile.busyAction.value?.startsWith('unblock-ip:')" :checking="unblockOperation.checking.value" :error="profile.error.value ?? unblockOperation.error.value" @update:open="!$event && (unblockingIP = null)" @confirm="unblockIP" @refresh="unblockOperation.refresh" />
  </section>
</template>
<style scoped>
.admin-profile { grid-template-columns: minmax(0, 1fr); }
</style>
