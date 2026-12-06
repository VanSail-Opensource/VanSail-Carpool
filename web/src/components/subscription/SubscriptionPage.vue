<script setup lang="ts">
import { watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { subscriptionApi } from '@/api/subscription'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { useI18n } from '@/i18n'
import HostLinkRow from './HostLinkRow.vue'
import { useSubscriptionData } from './useSubscriptionData'
import SubscriptionFormats from './SubscriptionFormats.vue'

const { value: subscription, loading, error, refresh } = useSubscriptionData(subscriptionApi.subscription, 60_000, 'subscription.loadFailed', value => value?.ready === false ? 2000 : 60_000, undefined, () => null)
const route = useRoute()
const router = useRouter()
const { t } = useI18n()
watch(() => route.query.revoke, value => { if (value === '1') void router.replace({ path: '/home', query: { revoke: '1' } }) }, { immediate: true })
</script>

<template>
  <div class="page page--subscription">
    <header class="page-header"><h1>{{ t('subscription.title') }}</h1><p>{{ t('subscription.copy') }}</p></header>
    <InlineNotice v-if="error" tone="warning">{{ error }}</InlineNotice>
    <UButton v-if="error" color="neutral" variant="outline" :label="t('common.tryAgain')" @click="refresh()" />
    <div v-if="loading" class="subscription-page__loading" role="status">
      <span class="sr-only">{{ t('common.loading') }}</span>
      <SkeletonBlock height="11rem" /><SkeletonBlock height="10rem" />
    </div>
    <div v-else-if="subscription?.subscriptionUrl" class="subscription-page__workspace">
      <section class="section-block subscription-page__inventory">
        <div class="section-heading"><h2>{{ t('subscription.hosts') }}</h2></div>
        <ul v-if="subscription.hosts.length" class="subscription-page__hosts"><HostLinkRow v-for="host in subscription.hosts" :key="host.uuid" :host="host" @saved="refresh()" /></ul>
        <p v-else class="subscription-page__empty">{{ t('subscription.noHosts') }}</p>
      </section>
      <SubscriptionFormats :key="subscription.subscriptionUrl ?? ''" class="subscription-page__formats" />
    </div>
    <section v-else-if="subscription?.ready === false" class="section-block grid gap-3"><h2>{{ t('subscription.firstSyncPending') }}</h2><p class="text-sm text-muted">{{ t('subscription.firstSyncHint') }}</p><UButton variant="outline" color="neutral" :label="t('common.refresh')" @click="refresh()" /></section>
    <section v-else-if="subscription" class="section-block empty-inline">
      <div><h2>{{ t('subscription.noCombo') }}</h2><p>{{ t('subscription.noComboHint') }}</p><UButton to="/catalog" :label="t('nav.explore')" color="neutral" variant="outline" /></div>
    </section>
  </div>
</template>

<style scoped>
.page--subscription { display: grid; gap: 1rem; max-width: 1240px; }
.page--subscription .page-header { margin-bottom: 0; }
.subscription-page__loading, .subscription-page__workspace { display: grid; gap: 1rem; min-width: 0; }
.subscription-page__workspace > * { min-width: 0; }
.subscription-page__hosts { list-style: none; margin: 0; padding: 0; }
.subscription-page__empty, .section-heading small { margin: 0; color: var(--text-muted); font-size: 0.8rem; }
@media (min-width: 1180px) {
  .subscription-page__workspace { grid-template-columns: minmax(0, 1.5fr) minmax(17rem, 1fr); align-items: start; }
  .subscription-page__loading { grid-template-columns: minmax(0, 1.5fr) minmax(17rem, 1fr); }
}
</style>
