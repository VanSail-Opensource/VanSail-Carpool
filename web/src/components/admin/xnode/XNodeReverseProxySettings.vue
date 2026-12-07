<script setup lang="ts">
import { computed, watch } from 'vue'
import type { XNode } from '@/api/xnode'
import { useI18n } from '@/i18n'
import InlineNotice from '@/components/common/InlineNotice.vue'

const props = withDefaults(defineProps<{ nodes?: readonly XNode[]; nodeId?: string; disabled?: boolean }>(), { nodes: () => [], nodeId: '', disabled: false })
const mode = defineModel<'normal' | 'reverse_proxy'>('mode', { required: true })
const entryNodeId = defineModel<string>('entryNodeId', { required: true })
const emit = defineEmits<{ valid: [value: boolean] }>()
const { t } = useI18n()
const entryOptions = computed(() => props.nodes
  .filter(node => node.id !== props.nodeId && node.enabled && node.mode !== 'reverse_proxy' && !node.retiredAt && !node.removingAt)
  .map(node => ({ value: node.id, label: node.name })))
const valid = computed(() => mode.value === 'normal' ? entryNodeId.value === '' : entryNodeId.value !== '')
watch(valid, value => emit('valid', value), { immediate: true })
function setMode(value: 'normal' | 'reverse_proxy'): void {
  mode.value = value
  if (value === 'normal') entryNodeId.value = ''
}
</script>

<template>
  <section class="reverse-proxy-settings" :aria-label="t('xnode.reverseProxy.title')">
    <UFormField :label="t('xnode.reverseProxy.mode')" :hint="t('xnode.reverseProxy.modeHint')">
      <USelect :model-value="mode" :disabled="props.disabled" :items="[{ value: 'normal', label: t('xnode.reverseProxy.normal') }, { value: 'reverse_proxy', label: t('xnode.reverseProxy.terminal') }]" class="w-full" @update:model-value="setMode($event as 'normal' | 'reverse_proxy')" />
    </UFormField>
    <template v-if="mode === 'reverse_proxy'">
      <UFormField :label="t('xnode.reverseProxy.entryProfile')" :hint="t('xnode.reverseProxy.entryProfileHint')" required>
        <USelect :model-value="entryNodeId" :disabled="props.disabled" :items="entryOptions" class="w-full" @update:model-value="entryNodeId = String($event)" />
      </UFormField>
      <InlineNotice tone="info">{{ t('xnode.reverseProxy.autoHint') }}</InlineNotice>
    </template>
  </section>
</template>

<style scoped>
.reverse-proxy-settings { display: grid; gap: 1rem; padding-top: 1rem; border-top: 1px solid var(--line); }
@media (prefers-reduced-motion: reduce) { .reverse-proxy-settings { scroll-behavior: auto; } }
</style>
