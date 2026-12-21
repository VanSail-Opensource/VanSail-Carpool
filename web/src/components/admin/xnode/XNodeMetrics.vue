<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { XNodeMetrics, XNode } from '@/api/xnode'
import { useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { metricRate } from './metricRows'
import XNodeMetricRow from './XNodeMetricRow.vue'
import XNodeLogs from './XNodeLogs.vue'
import { useMetricSamples } from '@/composables/useMetricSamples'

const props = defineProps<{ metrics: XNodeMetrics | null; pending?: boolean; nodes?: XNode[] }>()
const { t } = useI18n()
const liveNodes = computed(() => props.metrics?.nodes ?? [])
const names = computed(() => new Map(props.nodes?.map(node => [node.id, node.name]) ?? []))
const logging = shallowRef<{ id: string; name: string } | null>(null)
const logsOpen = computed({ get: () => logging.value !== null, set: open => { if (!open) logging.value = null } })
const withoutReports = computed(() => {
  const reported = new Set(liveNodes.value.map(node => node.nodeId))
  return props.nodes?.filter(node => !reported.has(node.id)) ?? []
})
function viewLogs(id: string) { logging.value = { id, name: names.value.get(id) ?? id } }
const { series, append } = useMetricSamples()
watch(() => props.metrics, value => {
  if (!value) return
  const values: Record<string, number> = {}
  for (const node of value.nodes) {
    if (node.stale || !node.telemetryAvailable) continue
    const machine = node.machine as Record<string, unknown>
    const cpu = Array.isArray(machine.cpu_usage) ? machine.cpu_usage.filter((item): item is number => typeof item === 'number' && Number.isFinite(item)) : []
    const memory = machine.memory as { usedPercent?: number } | undefined
    if (cpu.length) values[`${node.nodeId}:cpu`] = cpu.reduce((sum, item) => sum + item, 0) / cpu.length
    if (typeof memory?.usedPercent === 'number') values[`${node.nodeId}:memory`] = memory.usedPercent
  }
  append(Date.parse(value.fetchedAt), values)
}, { immediate: true })
</script>

<template>
  <section class="fleet-metrics" aria-labelledby="fleet-metrics-heading">
    <header class="metrics-heading">
      <h3 id="fleet-metrics-heading">{{ t('xnode.workspace.metricsLogs') }}</h3>
      <time v-if="metrics" :datetime="metrics.fetchedAt">{{ t('xnode.workspace.lastReport', { time: formatDateTime(metrics.fetchedAt) }) }}</time>
    </header>
    <LoadingPlaceholder v-if="pending && !metrics" variant="compact" />
    <dl v-if="metrics" class="metrics-summary">
      <div><dt>{{ t('xnode.onlineNodes') }}</dt><dd>{{ metrics.onlineNodes }} / {{ metrics.totalNodes }}</dd></div>
      <div><dt>{{ t('xnode.connections') }}</dt><dd>{{ metrics.totalConnections ?? t('common.notAvailable') }}</dd></div>
      <div><dt>{{ t('xnode.upload') }}</dt><dd>{{ metricRate(metrics.uploadBytesPerSecond) }}</dd></div>
      <div><dt>{{ t('xnode.download') }}</dt><dd>{{ metricRate(metrics.downloadBytesPerSecond) }}</dd></div>
    </dl>
    <p v-if="!pending && !liveNodes.length" class="text-muted">{{ t('xnode.noMetrics') }}</p>
    <div class="metric-rows">
      <XNodeMetricRow
        v-for="node in liveNodes"
        :key="node.nodeId"
        v-memo="[node.nodeId, node.reportedAt, node.connected, node.ready, node.stale, node.telemetryL1Seconds]"
        :node="node"
        :name="names.get(node.nodeId) ?? node.nodeId"
        :cpu="series[`${node.nodeId}:cpu`] ?? []"
        :memory="series[`${node.nodeId}:memory`] ?? []"
        @logs="viewLogs(node.nodeId)"
      />
      <div v-for="node in withoutReports" :key="node.id" class="metric-unreported">
        <strong>{{ node.name }}</strong>
        <UButton color="neutral" variant="ghost" icon="i-ph-terminal-window" :label="t('xnode.logs')" :aria-label="t('xnode.viewLogs', { name: node.name })" @click="viewLogs(node.id)" />
      </div>
    </div>
    <XNodeLogs v-if="logging" v-model:open="logsOpen" :node-id="logging.id" :name="logging.name" />
  </section>
</template>

<style scoped>
.fleet-metrics { container: metrics / inline-size; display: grid; min-width: 0; gap: 1rem; }
.metrics-heading, .metric-unreported { display: flex; align-items: baseline; flex-wrap: wrap; justify-content: space-between; gap: .65rem; }
.metrics-heading h3 { margin: 0; font-size: 1.25rem; }
.metrics-heading time, dt { color: var(--text-muted); font-size: .8rem; }
.metrics-summary { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; padding-block: .9rem; margin: 0; border-block: 1px solid var(--line); }
.metrics-summary dd { margin: .15rem 0 0; overflow-wrap: anywhere; font-weight: 650; font-size: 1.2rem; font-variant-numeric: tabular-nums; }
.metric-unreported { padding-block: .6rem; border-bottom: 1px solid var(--line); align-items: center; }
.metric-unreported strong { overflow-wrap: anywhere; min-width: 0; }
@container metrics (min-width: 34rem) { .metrics-summary { grid-template-columns: repeat(4, minmax(0, 1fr)); } }
</style>
