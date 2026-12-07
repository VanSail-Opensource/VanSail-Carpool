<script setup lang="ts">
import { computed, useId, watch } from 'vue'
import { motion } from 'motion-v'
import type { XNode } from '@/api/xnode'
import { useI18n } from '@/i18n'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SwitchField from '@/components/common/SwitchField.vue'

const props = withDefaults(defineProps<{ nodes?: readonly XNode[]; nodeId?: string; disabled?: boolean }>(), { nodes: () => [], nodeId: '', disabled: false })
const mode = defineModel<'normal' | 'reverse_proxy'>('mode', { required: true })
const entryNodeId = defineModel<string>('entryNodeId', { required: true })
const dedicatedIpv6 = defineModel<boolean>('dedicatedIpv6', { required: true })
const emit = defineEmits<{ valid: [value: boolean] }>()
const { t } = useI18n()
const { offset, transition } = useMotionPreferences()
const dedicatedId = useId()

const activeTerminals = computed(() => props.nodes.filter(node => node.id !== props.nodeId && node.mode === 'reverse_proxy' && !node.retiredAt && !node.removingAt))
const claimedEntries = computed(() => new Set(activeTerminals.value.filter(node => node.entryNodeId).map(node => node.entryNodeId as string)))
const hasActiveTerminal = computed(() => Boolean(props.nodeId) && activeTerminals.value.some(node => node.entryNodeId === props.nodeId))
const entryOptions = computed(() => props.nodes
  .filter(node => node.id !== props.nodeId && node.enabled && node.mode !== 'reverse_proxy' && !node.retiredAt && !node.removingAt && (!claimedEntries.value.has(node.id) || node.id === entryNodeId.value))
  .map(node => ({ value: node.id, label: node.name })))
const valid = computed(() => mode.value === 'normal' ? entryNodeId.value === '' : (entryNodeId.value !== '' && entryOptions.value.some(item => item.value === entryNodeId.value)))
watch(valid, value => emit('valid', value), { immediate: true })
function setMode(value: 'normal' | 'reverse_proxy'): void {
  mode.value = value
  if (value === 'normal') entryNodeId.value = ''
}
</script>

<template>
  <section class="reverse-proxy-settings" :aria-label="t('xnode.reverseProxy.title')">
    <SwitchField :id="dedicatedId" v-model="dedicatedIpv6" :disabled="props.disabled" :label="t('xnode.reverseProxy.dedicatedIpv6')" :help="t('xnode.reverseProxy.dedicatedIpv6Hint')" />
    <InlineNotice v-if="hasActiveTerminal" tone="warning">{{ t('xnode.reverseProxy.activeEntryLocked') }}</InlineNotice>
    <UFormField :label="t('xnode.reverseProxy.mode')" :description="t('xnode.reverseProxy.modeHint')">
      <USelect :model-value="mode" :disabled="props.disabled || hasActiveTerminal" :items="[{ value: 'normal', label: t('xnode.reverseProxy.normal') }, { value: 'reverse_proxy', label: t('xnode.reverseProxy.terminal') }]" class="w-full" @update:model-value="setMode(($event || 'normal') as 'normal' | 'reverse_proxy')" />
    </UFormField>
    <motion.div v-if="mode === 'reverse_proxy'" :initial="{ opacity: 0, y: offset(6) }" :animate="{ opacity: 1, y: 0 }" :transition="transition()" class="grid gap-4">
      <InlineNotice v-if="!entryOptions.length" tone="warning">{{ t('xnode.reverseProxy.emptyEntries') }}</InlineNotice>
      <UFormField v-else :label="t('xnode.reverseProxy.entryProfile')" :description="t('xnode.reverseProxy.entryProfileHint')" required>
        <USelect :model-value="entryNodeId" :disabled="props.disabled" :items="entryOptions" class="w-full" @update:model-value="entryNodeId = $event ? String($event) : ''" />
      </UFormField>
      <InlineNotice tone="info">{{ t('xnode.reverseProxy.autoHint') }}</InlineNotice>
    </motion.div>
  </section>
</template>

<style scoped>
.reverse-proxy-settings { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1rem; padding-top: 1rem; border-top: 1px solid var(--line); }
</style>
