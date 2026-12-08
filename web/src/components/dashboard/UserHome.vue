<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import InlineNotice from '@/components/common/InlineNotice.vue'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { useCommunityAccess } from '@/composables/useCommunityAccess'
import { useDashboard } from '@/composables/useDashboard'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import BalanceHero from './BalanceHero.vue'
import ComingSoonLinks from './ComingSoonLinks.vue'
import EntitlementSummary from './EntitlementSummary.vue'
import SubscriptionPanel from './SubscriptionPanel.vue'
import KnowledgeHomeCard from '@/components/knowledge/KnowledgeHomeCard.vue'
import AddBalanceGuide from './AddBalanceGuide.vue'
import HomePreferences from './HomePreferences.vue'
import NewUserJourney from './NewUserJourney.vue'
import UsagePanel from './UsagePanel.vue'
import UsageBreakdownPanel from './UsageBreakdownPanel.vue'
import MemberLiveMetrics from './MemberLiveMetrics.vue'
import type { ActivityStatus } from './memberActivity'

const {
  dashboard, loading, refreshing, error, revoking, revokeBlocked, revokeReceipt,
  revokeChecking, revokeError, revokeSubscription, refreshRevoke, usageRatio, activeSquadNames, load,
} = useDashboard()
const { activeCombo: hasValidCombo, hasAccess: hasMemberAccess, loading: accessLoading, refresh: refreshCommunityAccess } = useCommunityAccess()
const sessionStore = useSessionStore()

// The shell access read covers combo, live balance and durable paid-traffic
// evidence. Dashboard fields add the current purchase and first-sync state.
const hasAccess = computed(() => hasMemberAccess.value || dashboard.value?.activePurchase != null || Boolean(dashboard.value?.subscriptionReady))
const isNewUser = computed(() => !sessionStore.isAdmin && !accessLoading.value && !hasAccess.value)
// The limit-based Usage meter only describes a fixed-term combo quota. A
// pay-as-you-go-only account has no meaningful limit percentage, so the panel
// and its empty state stay hidden while Usage Breakdown remains available.
const hasTrafficLimit = computed(() => {
  const limit = dashboard.value?.statistics?.trafficLimitBytes
  if (!limit) return false
  try {
    return BigInt(limit) > 0n
  } catch {
    return false
  }
})
const showUsagePanel = computed(() => hasValidCombo.value && hasTrafficLimit.value)
const showUsageEmptyState = computed(() => Boolean(dashboard.value?.activePurchase) && !dashboard.value?.statistics)
const hasUsageCard = computed(() => (showUsagePanel.value && Boolean(dashboard.value?.statistics)) || showUsageEmptyState.value)
const hasEntitlementCard = computed(() => Boolean(dashboard.value?.activePurchase || dashboard.value?.queuedPurchase))
const queuedCancellationNotice = shallowRef(false)
const activity = shallowRef<ActivityStatus>('unavailable')
const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const reissueOrderId = computed(() => typeof route.query.reissue === 'string' && route.query.reissue ? route.query.reissue : undefined)
// The add-balance guide opens the sheet from local state so it never depends on
// a router round-trip; redirected `?topUp=1` requests still work the same way.
const localTopUpRequested = shallowRef(false)
const topUpRequested = computed(() => localTopUpRequested.value || (route.query.topUp === '1' && !reissueOrderId.value))
const revokeRequested = computed(() => route.query.revoke === '1')
watch(() => route.query.addSquads, value => { if (value === '1') void router.replace({ path: '/settings', query: { addSquads: '1' } }) }, { immediate: true })
const autoRenewalFailureMessage = computed(() => {
  const reason = dashboard.value?.autoRenewalFailure?.reason
  if (!reason) return null
  const key = `home.autoRenewalReason.${reason}`
  const localized = t(key)
  return localized === key ? t('home.autoRenewalFailureGeneric') : localized
})

async function handlePaid(): Promise<void> {
  await load({ quiet: true })
  await refreshCommunityAccess()
}

async function handleQueuedCancelled(): Promise<void> {
  queuedCancellationNotice.value = true
  await load({ quiet: true })
}

async function handleAutoRenewalChanged(): Promise<void> {
  await load({ quiet: true })
}


function consumeTopUpRequest(): void {
  localTopUpRequested.value = false
  if (route.query.topUp !== '1') return
  const query = { ...route.query }
  delete query.topUp
  void router.replace({ name: 'home', query }).catch(() => undefined)
}

function consumeReissueRequest(): void {
  if (!reissueOrderId.value) return
  const query = { ...route.query }
  delete query.reissue
  void router.replace({ name: 'home', query })
}

function requestTopUp(): void {
  localTopUpRequested.value = true
}

function handleRevokeSubscription(): void {
  if (revokeRequested.value) consumeRevokeRequest()
  void revokeSubscription()
}

function consumeRevokeRequest(): void {
  if (route.query.revoke !== '1') return
  const query = { ...route.query }
  delete query.revoke
  void router.replace({ name: 'home', query }).catch(() => undefined)
}

</script>

<template>
  <div class="page page--home">
    <template v-if="loading">
      <span class="sr-only" role="status">{{ $t('common.loading') }}</span>
      <SkeletonBlock height="13rem" />
      <div class="content-grid">
        <SkeletonBlock height="18rem" />
        <SkeletonBlock height="18rem" />
      </div>
    </template>
    <template v-else-if="dashboard">
      <h1 class="sr-only home-page__title">{{ $t('nav.home') }}</h1>
      <div class="home-layout">
        <BalanceHero
          :balance="dashboard.balance"
          :open-top-up="topUpRequested"
          :reissue-order-id="reissueOrderId"
          :show-action="hasAccess"
          @paid="handlePaid"
          @top-up-request-consumed="consumeTopUpRequest"
          @reissue-request-consumed="consumeReissueRequest"
        />
        <KnowledgeHomeCard v-if="isNewUser" />
        <div class="home-layout__columns">
          <div class="home-alerts">
            <InlineNotice v-if="error && error !== revokeError" tone="warning">
              {{ error }}
              <UButton color="neutral" variant="link" :label="$t('common.tryAgain')" :loading="refreshing" data-haptic="retry" @click="load({ quiet: true })" />
            </InlineNotice>
            <OperationStatusNotice v-if="revokeReceipt?.status !== 'succeeded'" :receipt="revokeReceipt" :error="revokeError" :checking="revokeChecking" @refresh="refreshRevoke" />
            <InlineNotice v-if="revokeReceipt?.status === 'succeeded'" tone="success" :title="$t('dashboard.linkReplaced')">{{ $t('dashboard.previousLinkInvalid') }}</InlineNotice>
            <InlineNotice v-if="autoRenewalFailureMessage" tone="warning" :title="$t('home.autoRenewalFailureTitle')">{{ autoRenewalFailureMessage }}</InlineNotice>
            <InlineNotice v-if="queuedCancellationNotice" tone="success">{{ $t('home.queuedCancelled') }}</InlineNotice>
          </div>
          <SubscriptionPanel
            v-if="hasAccess"
            :subscription-url="dashboard.subscriptionUrl"
            :revoking="revoking"
            :revoke-blocked="revokeBlocked"
            :open-revoke="revokeRequested"
            show-details
            @revoke="handleRevokeSubscription"
            @revoke-request-consumed="consumeRevokeRequest"
          />
          <AddBalanceGuide v-else :class="{ 'home-layout__span-full': !isNewUser }" @add-balance="requestTopUp" />
          <NewUserJourney v-if="isNewUser" />
          <MemberLiveMetrics v-if="hasAccess" @activity="activity = $event" />
          <template v-if="hasAccess">
            <UsageBreakdownPanel class="home-layout__usage" :class="{ 'home-layout__span-full': !hasUsageCard && !hasEntitlementCard }" />
            <UsagePanel
              v-if="showUsagePanel && dashboard.statistics"
              class="home-layout__usage"
              :statistics="dashboard.statistics"
              :activity="activity"
              :ratio="usageRatio"
              :stale="dashboard.statisticsStale"
              :fetched-at="dashboard.fetchedAt"
            />
            <section v-else-if="showUsageEmptyState" class="section-block home-usage home-usage--empty home-layout__usage empty-inline">
              <div><h3>{{ $t('dashboard.noStatistics') }}</h3><p>{{ $t('dashboard.statisticsPending') }}</p></div>
            </section>
            <EntitlementSummary
              :class="{ 'home-layout__span-full home-ride--wide': hasUsageCard }"
              :active="dashboard.activePurchase"
              :queued="dashboard.queuedPurchase"
              :squad-names="activeSquadNames"
              @queued-cancelled="handleQueuedCancelled"
              @auto-renewal-changed="handleAutoRenewalChanged"
            />
          </template>
          <HomePreferences v-else-if="isNewUser" class="home-layout__span-full" />
          <ComingSoonLinks :has-valid-combo="hasValidCombo" />
        </div>
      </div>
    </template>
    <div v-else class="error-state" role="alert">
      <h1>{{ $t('dashboard.unavailable') }}</h1>
      <p>{{ error ?? $t('dashboard.loadFailed') }}</p>
      <UButton :label="$t('common.tryAgain')" data-haptic="retry" @click="load()" />
    </div>
  </div>
</template>
