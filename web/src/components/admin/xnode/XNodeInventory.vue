<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import type { XNode, XNodeConfiguration, XNodeMetrics } from '@/api/xnode'
import { useI18n } from '@/i18n'
import { nodeStatus } from './nodeStatus'

const props = defineProps<{ nodes: XNode[]; configurations: XNodeConfiguration[]; metrics: XNodeMetrics | null; busy: boolean; enrollingId: string }>()
const emit = defineEmits<{ add: []; edit: [node: XNode]; command: [node: XNode]; enroll: [node: XNode]; remove: [node: XNode]; configurations: [] }>()
const { t } = useI18n()
const query = shallowRef('')
const selectedStatus = shallowRef('all')
const configurationNames = computed(() => new Map(props.configurations.map(item => [item.id, item.name])))
const observations = computed(() => new Map(props.metrics?.nodes.map(item => [item.nodeId, item])))
const rows = computed(() => props.nodes.map(node => ({
  node,
  status: node.removingAt ? { label: 'nodeRemoval.pending', color: 'warning' as const } : nodeStatus(observations.value.get(node.id)),
  configuration: configurationNames.value.get(node.configId),
})))
const statusOptions = computed(() => {
  const keys = new Set(rows.value.map(row => row.status.label))
  if (selectedStatus.value !== 'all') keys.add(selectedStatus.value)
  return [{ value: 'all', label: t('xnode.workspace.allStatuses') }, ...Array.from(keys, value => ({ value, label: t(value) }))]
})
const visible = computed(() => {
  const needle = query.value.trim().toLowerCase()
  return rows.value.filter(({ node, configuration, status }) =>
    (selectedStatus.value === 'all' || status.label === selectedStatus.value)
    && (!needle || [node.name, node.countryCode, node.providerName, configuration].some(value => value?.toLowerCase().includes(needle))),
  )
})
const byId = computed(() => new Map(props.nodes.map(node => [node.id, node])))
const terminalByEntry = computed(() => new Map(props.nodes
  .filter(node => node.mode === 'reverse_proxy' && node.entryNodeId && !node.retiredAt && !node.removingAt)
  .map(node => [node.entryNodeId as string, node])))
function clearFilters() { query.value = ''; selectedStatus.value = 'all' }
</script>

<template>
  <section class="node-inventory" aria-labelledby="inventory-heading">
    <header class="inventory-heading">
      <h3 id="inventory-heading">{{ t('xnode.tabs.nodes') }} <span>{{ nodes.length }}</span></h3>
      <UButton icon="i-ph-plus-bold" :disabled="busy || !configurations.length" :label="t('xnode.addNode')" @click="emit('add')" />
    </header>
    <UAlert v-if="!configurations.length" color="neutral" variant="soft" :title="t('xnode.configurationFirst')" :actions="[{ label: t('xnode.tabs.configurations'), disabled: busy, onClick: () => emit('configurations') }]" />
    <p v-if="!nodes.length" class="text-muted">{{ t('xnode.noNodes') }}</p>
    <template v-else>
      <div class="node-filters">
        <UFormField :label="t('xnode.workspace.search')">
          <UInput v-model="query" type="search" icon="i-ph-magnifying-glass" :placeholder="t('xnode.workspace.searchHint')" class="w-full" />
        </UFormField>
        <UFormField :label="t('adminWorkspace.status')">
          <USelect v-model="selectedStatus" :items="statusOptions" class="w-full" />
        </UFormField>
      </div>
      <div v-if="query || selectedStatus !== 'all'" class="inventory-results">
        <span role="status">{{ t('xnode.workspace.matchCount', { shown: visible.length, total: nodes.length }) }}</span>
        <UButton variant="link" color="neutral" :label="t('common.clear')" @click="clearFilters" />
      </div>
      <p v-if="!visible.length" class="text-muted">{{ t('xnode.workspace.noMatches') }}</p>
      <ul v-else class="node-list">
        <li v-for="{ node, status, configuration } in visible" :key="node.id" class="xnode-row">
          <div class="xnode-identity">
            <strong>{{ node.name }}</strong>
            <small>{{ [
              node.countryCode,
              node.providerName,
              configuration,
              node.mode === 'reverse_proxy' && t('xnode.reverseProxy.badge'),
              node.mode === 'reverse_proxy' && node.entryNodeId && byId.get(node.entryNodeId) && t('xnode.reverseProxy.linkedEntry', { name: byId.get(node.entryNodeId)!.name }),
              node.mode !== 'reverse_proxy' && terminalByEntry.get(node.id) && t('xnode.reverseProxy.linkedTerminal', { name: terminalByEntry.get(node.id)!.name }),
              node.dedicatedIpv6 && t('xnode.reverseProxy.dedicatedIpv6Badge'),
              !node.enabled && t('common.disabled'),
            ].filter(Boolean).join(' · ') }}</small>
          </div>
          <UBadge class="xnode-status" :color="status.color" variant="subtle">{{ t(status.label) }}</UBadge>
          <div class="xnode-actions" role="group" :aria-label="node.name">
            <UButton variant="ghost" color="neutral" icon="i-ph-terminal-window" :disabled="busy || !!node.removingAt" :aria-label="t('nodeAdmin.command')" :title="t('nodeAdmin.command')" @click="emit('command', node)" />
            <UButton variant="ghost" color="neutral" icon="i-ph-pencil-simple-bold" :disabled="busy || !!node.removingAt" :aria-label="t('common.edit')" :title="t('common.edit')" @click="emit('edit', node)" />
            <UButton variant="ghost" color="neutral" icon="i-ph-key-bold" :loading="enrollingId === node.id" :disabled="!!node.removingAt || !!enrollingId || busy" :aria-label="t('xnode.enroll')" :title="t('xnode.enroll')" @click="emit('enroll', node)" />
            <UButton variant="ghost" color="error" icon="i-ph-trash" :disabled="busy || !!node.removingAt" :aria-label="t('nodeRemoval.remove')" :title="t('nodeRemoval.remove')" @click="emit('remove', node)" />
          </div>
        </li>
      </ul>
    </template>
  </section>
</template>

<style scoped>
.node-inventory { container: inventory / inline-size; display: grid; gap: 1rem; min-width: 0; }
.inventory-heading, .inventory-results { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .5rem; }
.inventory-heading h3 { display: flex; align-items: baseline; gap: .45rem; margin: 0; font-size: 1.25rem; }
.inventory-heading h3 span, .inventory-results { color: var(--text-muted); font-size: .85rem; font-variant-numeric: tabular-nums; }
.node-filters { display: grid; grid-template-columns: minmax(0, 1fr); gap: .65rem; }
.node-list { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--line); }
.xnode-row { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: .45rem .75rem; align-items: center; padding-block: .75rem; border-bottom: 1px solid var(--line); }
.xnode-identity { min-width: 0; overflow-wrap: anywhere; }
.xnode-identity strong, .xnode-identity small { display: block; }
.xnode-identity small { color: var(--text-muted); }
.xnode-status { max-width: 100%; white-space: normal; }
.xnode-actions { grid-column: 1 / -1; display: flex; gap: .25rem; justify-self: end; }
.xnode-actions :deep(button) { min-width: 44px; min-height: 44px; justify-content: center; }
@container inventory (min-width: 26rem) { .node-filters { grid-template-columns: minmax(0, 1fr) minmax(9rem, auto); } }
@container inventory (min-width: 36rem) {
  .xnode-row { grid-template-columns: minmax(0, 1fr) auto auto; }
  .xnode-actions { grid-column: 3; }
}
</style>
