<script setup lang="ts">
import { computed, shallowRef, watch, type DeepReadonly } from 'vue'
import type { XNodeSubscription } from '@/api/xnodeMember'
import { useClipboard } from '@/composables/useClipboard'
import { useI18n } from '@/i18n'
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
const { copied, copy, reset } = useClipboard()
const copyFailed = shallowRef(false)
watch(url, () => { reset(); copyFailed.value = false }, { flush: 'sync' })
async function copyLink() {
  const value = url.value
  if (!value) return
  const success = await copy(value)
  if (value === url.value) copyFailed.value = !success
}
</script>

<template>
  <div class="grid min-w-0 gap-3">
    <h2>{{ t('publicSubscription.clientConfiguration') }}</h2>
    <ClientFormatFields v-model:format="format" v-model:template="template" :enabled="metadata.formats" :options="options" />
    <UButton class="justify-self-start" color="neutral" variant="outline" :icon="copied ? 'i-ph-check-bold' : 'i-ph-copy'" :label="t(copied ? 'common.copied' : 'publicSubscription.copyClient')" :disabled="!url" @click="copyLink" />
    <template v-if="copyFailed">
      <p role="alert" class="text-sm text-muted">{{ t('publicSubscription.copyFailed') }}</p>
      <UInput :model-value="url" readonly :aria-label="t('publicSubscription.url')" class="w-full font-mono" />
    </template>
  </div>
</template>
