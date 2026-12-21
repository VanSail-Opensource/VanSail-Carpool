<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import type { XNodeMetrics } from '@/api/xnode'
import type { MetricSample } from '@/composables/useMetricSamples'
import { useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import MetricLineChart from '@/components/common/MetricLineChart.vue'
import XNodeMetricSection from './XNodeMetricSection.vue'
import { metricLabel, metricRate } from './metricRows'
import { nodeStatus } from './nodeStatus'

const props = defineProps<{ node: XNodeMetrics['nodes'][number]; name: string; cpu: MetricSample[]; memory: MetricSample[] }>()
const emit = defineEmits<{ logs: [] }>()
const { t } = useI18n()
const expanded = shallowRef(false)
const status = computed(() => {
  const state = nodeStatus(props.node)
  return state.label === 'xnode.online' && !props.node.telemetryAvailable
    ? { label: 'xnode.metricsUnavailable', color: 'neutral' as const } : state
})
const pressure = computed(() => {
  const raw = (props.node.pressure ?? {}) as { level?: string; conntrack_pct?: number; fd_pct?: number }
  const level = raw.level ?? ''
  if (!level) return null
  const color = level === 'red' || level === 'orange' ? 'error' : level === 'yellow' ? 'warning' : 'success'
  return { level: level.toUpperCase(), color: color as 'error' | 'warning' | 'success' }
})
const featureChips = computed(() => {
  const raw = (props.node.featureStates ?? {}) as Record<string, { mode?: string; state?: string; reason?: string }>
  return Object.entries(raw).map(([key, val]) => ({
    key,
    state: val?.mode ?? val?.state ?? 'unknown',
    reason: val?.reason ?? '',
  }))
})
const fields = computed(() => expanded.value ? Object.entries(props.node.machine ?? {}) : [])
function toggle(event: globalThis.Event) { expanded.value = (event.currentTarget as InstanceType<typeof globalThis.HTMLDetailsElement>).open }
</script>

<template>
  <div class="metric-record">
    <details class="node-metrics" @toggle="toggle">
      <summary>
        <UIcon name="i-ph-caret-right-bold" class="metric-caret" aria-hidden="true" />
        <span class="min-w-0 flex-1 break-words">{{ name }}</span>
        <div class="flex items-center gap-1.5 flex-wrap justify-end">
          <UBadge v-if="pressure" :color="pressure.color" variant="subtle" size="xs">{{ t('advanced.admin.pressure') }} · {{ pressure.level }}</UBadge>
          <UBadge v-if="node.telemetryL1Seconds" color="neutral" variant="subtle" size="xs">{{ t('advanced.admin.cadence', { seconds: node.telemetryL1Seconds }) }}</UBadge>
          <UBadge :color="status.color" variant="subtle">{{ t(status.label) }}</UBadge>
        </div>
      </summary>
      <template v-if="expanded">
        <div class="metrics-meta">
          <span v-if="node.version">{{ node.version }}</span>
          <span v-if="node.xrayVersion">Xray {{ node.xrayVersion }}</span>
          <time v-if="node.reportedAt" :datetime="node.reportedAt">{{ formatDateTime(node.reportedAt) }}</time>
          <span v-if="node.available">{{ metricRate(node.uploadBytesPerSecond) }} ↑ · {{ metricRate(node.downloadBytesPerSecond) }} ↓</span>
        </div>
        <div v-if="featureChips.length" class="feature-chips">
          <UBadge
            v-for="chip in featureChips"
            :key="chip.key"
            :color="chip.state === 'on' || chip.state === 'active' ? 'success' : chip.state === 'degraded' || chip.state === 'user_space_only' ? 'warning' : 'neutral'"
            variant="subtle"
            size="xs"
            :title="chip.reason"
          >
            {{ chip.key }}: {{ chip.state }}<template v-if="chip.reason"> ({{ chip.reason }})</template>
          </UBadge>
        </div>
        <div v-if="node.telemetryAvailable" class="metrics-sections"><MetricLineChart :samples="cpu" :label="t('adminNative.cpu')" unit="percent" /><MetricLineChart :samples="memory" :label="t('adminNative.memory')" unit="percent" /></div>
        <div v-if="node.telemetryAvailable" class="metrics-sections"><XNodeMetricSection v-for="[key, value] in fields" :key="key" :value="value" :label="metricLabel(key)" :prefix="key" /><XNodeMetricSection :value="node.certificates" :label="t('xnode.certificates')" /></div>
      </template>
    </details>
    <UButton class="metric-logs" type="button" variant="ghost" color="neutral" icon="i-ph-terminal-window" :aria-label="t('xnode.viewLogs', { name })" :title="t('xnode.viewLogs', { name })" @click="emit('logs')" />
  </div>
</template>

<style scoped>
.metric-record { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: .5rem; align-items: start; border-bottom: 1px solid var(--line); padding-block: .4rem; }
.node-metrics { min-width: 0; }
.metric-caret { flex-shrink: 0; color: var(--text-muted); }
.node-metrics[open] .metric-caret { transform: rotate(90deg); }
.metric-logs { min-width: 44px; min-height: 44px; justify-content: center; }
summary { list-style: none; min-height: 44px; display: flex; align-items: center; justify-content: space-between; gap: 12px; cursor: pointer; padding-block: 8px; }
summary::-webkit-details-marker { display: none; }
.metrics-meta { color: var(--text-muted); font-size: 12px; display: flex; gap: 12px; flex-wrap: wrap; }
.feature-chips { display: flex; flex-wrap: wrap; gap: .35rem; padding-top: .5rem; }
.metrics-sections { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 8px 24px; padding-top: 12px; }
@media(max-width:600px) { .metrics-sections { grid-template-columns: minmax(0,1fr); } summary { gap: 8px; } }
</style>
