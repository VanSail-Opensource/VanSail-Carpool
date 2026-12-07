<script setup lang="ts">
import { computed, shallowRef, watch, type DeepReadonly } from 'vue'
import type { XNodeSubscription } from '@/api/xnodeMember'
import { useClipboard } from '@/composables/useClipboard'
import { useI18n } from '@/i18n'
import { selectFieldText } from '@/utils/browserClipboard'
import { isBrowserExperience } from '@/utils/experience'
import { isTelegramWebAppDetected, supportsTelegramVersion } from '@/utils/telegram'
import { downloadTelegramFile } from '@/utils/telegramCapabilities'
import ClientFormatFields from './ClientFormatFields.vue'
import { clientDownloadURL, subscriptionFormats, useClientTemplate, type SubscriptionFormat } from './useClientTemplate'

const props = defineProps<{ metadata: DeepReadonly<XNodeSubscription> }>()
const { t } = useI18n()
const preferred = shallowRef<SubscriptionFormat>('base64')
const format = computed({
  get: () => props.metadata.formats[preferred.value] ? preferred.value : subscriptionFormats.find(item => props.metadata.formats[item]) ?? 'base64',
  set: (value: SubscriptionFormat) => { preferred.value = value },
})
const { options, template } = useClientTemplate(() => props.metadata, () => format.value)
const url = computed(() => {
  const base = props.metadata.downloadUrl || props.metadata.url
  return base ? clientDownloadURL(base, format.value, template.value) : ''
})
const canTelegramDownload = computed(() => !isBrowserExperience() && isTelegramWebAppDetected() && supportsTelegramVersion('8.0') && Boolean(url.value))
const fileExtension: Record<SubscriptionFormat, string> = {
  base64: 'txt',
  native: 'txt',
  xray: 'json',
  'sing-box': 'json',
  clash: 'yaml',
  stash: 'yaml',
}
const { copied, failed: copyFailed, copy, reset } = useClipboard()
watch(url, reset, { flush: 'sync' })
function copyLink() {
  if (url.value) void copy(url.value)
}
function downloadConfig() {
  if (!url.value) return
  downloadTelegramFile(url.value, `vansail-${format.value}.${fileExtension[format.value]}`)
}
</script>

<template>
  <div class="grid min-w-0 gap-3">
    <h2>{{ t('publicSubscription.clientConfiguration') }}</h2>
    <ClientFormatFields v-model:format="format" v-model:template="template" :enabled="metadata.formats" :options="options" />
    <div class="flex flex-wrap items-center gap-2">
      <UButton color="neutral" variant="outline" :icon="copied ? 'i-ph-check-bold' : 'i-ph-copy'" :label="t(copied ? 'common.copied' : 'publicSubscription.copyClient')" :disabled="!url" data-haptic="copy" @click="copyLink" />
      <UButton v-if="canTelegramDownload" color="neutral" variant="soft" icon="i-ph-download-simple" :label="t('publicSubscription.downloadClient')" data-haptic="action" @click="downloadConfig" />
    </div>
    <template v-if="copyFailed">
      <p role="alert" class="text-sm text-muted">{{ t('publicSubscription.copyFailed') }}</p>
      <UInput :model-value="url" readonly autofocus :aria-label="t('publicSubscription.url')" class="w-full font-mono" @focus="selectFieldText" />
    </template>
  </div>
</template>
