<script setup lang="ts">
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { computed } from 'vue'
import { xnodeMemberApi } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import { useSubscriptionData } from './useSubscriptionData'
import SubscriptionFormatDiagnostics from './SubscriptionFormatDiagnostics.vue'
import SubscriptionTuningDiagnostics from './SubscriptionTuningDiagnostics.vue'
import MemberClientLink from './MemberClientLink.vue'

const { t } = useI18n()
const { value, loading, error, refresh } = useSubscriptionData(xnodeMemberApi.subscription)
const hasContent = computed(() => {
  const data = value.value
  if (loading.value || error.value) return true
  if (!data) return false
  return data.incomplete || data.active
    || Object.values(data.formatDiagnostics ?? {}).some(item => ['SUBSCRIPTION_FORMAT_RENDER_FAILED', 'SUBSCRIPTION_FORMAT_NO_ENDPOINTS', 'SUBSCRIPTION_ENDPOINTS_EXCLUDED'].includes(item.code))
    || (data.connectionOptions ?? []).some(item => item.state === 'unsupported' || item.state === 'endpoint-incompatible' || item.incompatibleHosts > 0)
})
</script>

<template>
  <section v-if="hasContent" class="section-block grid gap-3">
    <LoadingPlaceholder v-if="loading" :rows="2" />
    <MemberClientLink v-if="!loading && !error && value?.ready !== false && value?.active && (value.downloadUrl || value.url) && Object.values(value.formats).some(Boolean)" :metadata="value" />
    <p v-if="value?.active && !Object.values(value.formats).some(Boolean)" class="text-sm text-muted">{{ t('memberNodes.noFormats') }}</p>
    <p v-if="value?.incomplete" class="text-xs text-muted">{{ t('memberNodes.incomplete') }}</p>
    <SubscriptionFormatDiagnostics :diagnostics="value?.formatDiagnostics" />
    <SubscriptionTuningDiagnostics :items="value?.connectionOptions" />
    <div v-if="error" class="flex items-center gap-2"><span class="text-sm text-muted">{{ error }}</span><UButton variant="ghost" color="neutral" :label="t('common.tryAgain')" @click="refresh()" /></div>
  </section>
</template>
