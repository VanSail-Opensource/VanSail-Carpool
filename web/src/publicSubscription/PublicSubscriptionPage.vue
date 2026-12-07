<script setup lang="ts">
import { selectFieldText } from '@/utils/browserClipboard'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import SubscriptionFormatDiagnostics from '@/components/subscription/SubscriptionFormatDiagnostics.vue'
import SubscriptionTuningDiagnostics from '@/components/subscription/SubscriptionTuningDiagnostics.vue'
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import { en, zh_cn } from '@nuxt/ui/locale'
import { useI18n } from '@/i18n'
import SubscriptionFacts from './SubscriptionFacts.vue'
import { createLatestRequest } from '@/utils/latestRequest'
import { usePublicSubscription } from './usePublicSubscription'
import ClientFormatFields from '@/components/subscription/ClientFormatFields.vue'

const { t, locale, locales, setLocale } = useI18n()
const props = defineProps<{ token?: string }>()
const token = props.token ?? globalThis.location.pathname.split('/')[2] ?? ''
const subscription = usePublicSubscription(token)
const uiLocale = computed(() => locale.value === 'zh-CN' ? zh_cn : en)
const languages = computed(() => locales.value.map(value => ({ value, label: t(value === 'en' ? 'app.english' : 'app.simplifiedChinese') })))
const qrOpen = shallowRef(false)
const qr = shallowRef<string | null>(null)
const qrFailed = shallowRef(false)
const latest = createLatestRequest()
watch(() => [qrOpen.value, subscription.link.value] as const, async ([open, link]) => {
  const generation = latest.begin()
  qr.value = null; qrFailed.value = false
  if (!open || !link) { qrOpen.value = false; return }
  try {
    const { default: QRCode } = await import('qrcode')
    const value = await QRCode.toDataURL(link, { width: 280, margin: 3, errorCorrectionLevel: 'M', color: { dark: '#0a0e14', light: '#f1f6fb' } })
    if (latest.isCurrent(generation)) qr.value = value
  } catch { if (latest.isCurrent(generation)) qrFailed.value = true }
})
onScopeDispose(() => latest.dispose())
</script>

<template>
  <UApp :locale="uiLocale">
    <main class="subscription-page">
      <header class="subscription-header">
        <strong class="subscription-brand"><UIcon name="i-ph-intersect-square-bold" aria-hidden="true" />{{ t('app.name') }}</strong>
        <USelect :model-value="locale" :items="languages" :aria-label="t('app.language')" @update:model-value="setLocale" />
      </header>
      <section class="subscription-content" aria-labelledby="subscription-title">
        <h1 id="subscription-title">{{ t('publicSubscription.title') }}</h1>
        <LoadingPlaceholder v-if="subscription.loading.value && !subscription.metadata.value" variant="form" :rows="4" />
        <UAlert v-else-if="subscription.failed.value && !subscription.metadata.value" color="warning" variant="soft" :title="t('publicSubscription.unavailable')" :description="t('publicSubscription.unavailableHint')" :actions="[{ label: t('common.tryAgain'), onClick: subscription.load }]" />
        <template v-else-if="subscription.metadata.value">
          <SubscriptionFacts :metadata="subscription.metadata.value" />
          <UAlert v-if="subscription.failed.value" color="warning" variant="soft" :title="t('publicSubscription.refreshFailed')" :actions="[{ label: t('common.tryAgain'), onClick: subscription.load }]" />
          <UAlert v-if="!subscription.failed.value && subscription.metadata.value.ready !== false && subscription.metadata.value.incomplete" color="warning" variant="soft" :title="t('publicSubscription.incomplete')" />
          <UAlert v-if="!subscription.failed.value && subscription.metadata.value.ready === false" color="neutral" :title="t('subscription.firstSyncPending')" :description="t('subscription.firstSyncHint')" />
          <UAlert v-else-if="!subscription.failed.value && !subscription.metadata.value.active" color="neutral" variant="soft" :title="t('publicSubscription.noAccess')" />
          <UAlert v-else-if="!subscription.failed.value && !Object.values(subscription.metadata.value.formats).some(Boolean)" color="neutral" variant="soft" :title="t('memberNodes.noFormats')" />
          <section class="subscription-configuration" aria-labelledby="configuration-title" :aria-busy="subscription.loading.value">
            <h2 id="configuration-title">{{ t('publicSubscription.clientConfiguration') }}</h2>
            <div class="subscription-fields">
              <ClientFormatFields
                v-model:format="subscription.format.value" v-model:template="subscription.template.value"
                :enabled="subscription.metadata.value.formats" :options="subscription.options.value"
                :disabled="subscription.loading.value || subscription.failed.value || subscription.metadata.value.ready === false || !subscription.metadata.value.active"
              />
            </div>
            <UFormField :label="t('publicSubscription.url')">
              <UInput :model-value="subscription.link.value" readonly :aria-label="t('publicSubscription.url')" class="w-full font-mono" @focus="selectFieldText" />
            </UFormField>
            <div class="subscription-actions">
              <UButton :icon="subscription.copied.value ? 'i-ph-check-bold' : 'i-ph-copy'" :label="t(subscription.copied.value ? 'common.copied' : 'publicSubscription.copy')" :disabled="!subscription.link.value" @click="subscription.copy" />
              <UButton color="neutral" variant="outline" icon="i-ph-qr-code" :label="t('publicSubscription.qr')" :disabled="!subscription.link.value" @click="qrOpen = true" />
              <UButton v-if="subscription.importLink.value" :to="subscription.importLink.value" external color="neutral" variant="outline" :label="t('publicSubscription.import')" />
              <UButton :to="subscription.link.value || undefined" external target="_blank" rel="noopener noreferrer" color="neutral" variant="ghost" :disabled="!subscription.link.value" :label="t('publicSubscription.open')" />
            </div>
            <span class="sr-only" role="status">{{ subscription.copied.value ? t('common.copied') : '' }}</span>
            <p v-if="subscription.copyFailed.value" role="alert" class="text-sm text-muted">{{ t('publicSubscription.copyFailed') }}</p>
            <SubscriptionFormatDiagnostics :diagnostics="subscription.metadata.value.formatDiagnostics" />
            <SubscriptionTuningDiagnostics :items="subscription.metadata.value.connectionOptions" :format="subscription.format.value" />
          </section>
        </template>
      </section>
      <UModal v-model:open="qrOpen" :title="t('publicSubscription.qr')" :description="t('publicSubscription.qrHint')"><template #body><div class="grid place-items-center min-h-72"><img v-if="qr" :src="qr" :alt="t('publicSubscription.qr')" width="280" height="280" class="max-w-full" /><UAlert v-else-if="qrFailed" color="warning" :title="t('publicSubscription.qrFailed')" /><USkeleton v-else class="h-72 w-72 max-w-full" /></div></template></UModal>
    </main>
  </UApp>
</template>

<style scoped>
.subscription-page { max-width: 52rem; padding-inline: clamp(1rem, 4vw, 2.5rem); margin-inline: auto; }
.subscription-header, .subscription-brand { display: flex; align-items: center; gap: .65rem; }
.subscription-header { justify-content: space-between; padding-block: 1rem; border-bottom: 1px solid var(--line); }
.subscription-brand { min-width: 0; font-size: 1rem; line-height: 1.25; }
.subscription-brand :deep(.iconify) { color: var(--accent); font-size: 1.6rem; flex-shrink: 0; }
.subscription-content, .subscription-configuration, .subscription-fields { display: grid; grid-template-columns: minmax(0, 1fr); }
.subscription-content { gap: 1.5rem; padding-block: clamp(1.5rem, 5vw, 3.5rem); }
h1 { margin: 0; font-size: clamp(1.8rem, 4vw, 2.8rem); }
h2 { margin: 0; font-size: 1.2rem; }
.subscription-configuration { gap: 1rem; padding: clamp(1rem, 3vw, 1.75rem); border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.subscription-fields { gap: 1rem; }
.subscription-actions { display: flex; flex-wrap: wrap; gap: .5rem; }
.subscription-page :deep(:is(button, a, input, [role="combobox"])) { min-height: 44px; }
@media (min-width: 600px) {
  .subscription-fields:has(> :nth-child(2)) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
