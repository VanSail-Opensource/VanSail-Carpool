<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import { accountTemplate, subscriptionFormats, type SubscriptionFormat } from './useClientTemplate'

const props = defineProps<{
  enabled: Readonly<Record<string, boolean>>
  options: readonly { readonly id: string; readonly name: string }[]
  disabled?: boolean
}>()
const format = defineModel<SubscriptionFormat>('format', { required: true })
const template = defineModel<string>('template', { required: true })
const { t } = useI18n()
const formats = computed(() => subscriptionFormats.map(value => ({ value, label: t(`publicSubscription.formats.${value}`), disabled: !props.enabled[value] })))
const templates = computed(() => [{ value: accountTemplate, label: t('publicSubscription.accountTemplate') }, ...props.options.map(item => ({ value: item.id, label: item.name }))])
</script>

<template>
  <UFormField :label="t('publicSubscription.format')"><USelect v-model="format" :items="formats" :disabled="disabled || !formats.some(item => !item.disabled)" class="w-full" /></UFormField>
  <UFormField v-if="options.length" :label="t('publicSubscription.template')"><USelect v-model="template" :items="templates" :disabled="disabled" class="w-full" /></UFormField>
</template>
