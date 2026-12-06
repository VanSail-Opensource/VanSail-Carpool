<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'
import MemberMetricValue from './MemberMetricValue.vue'
import { buildBandwidthTiles, type BandwidthTile } from './liveMetricItems'

const props = defineProps<{ metrics: DeepReadonly<XNodeUserMetrics> | null }>()
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const rates = computed<BandwidthTile[]>(() => buildBandwidthTiles(props.metrics, t))
const samples = shallowRef<number[]>([])
const sampleLimit = 40

// The sparkline is owned by the live panel, not the polling composable, so it
// never outlives the mounted surface and never persists beyond the session.
watch(() => props.metrics, (value) => {
  if (!value) { samples.value = []; return }
  if (globalThis.document.hidden) return
  const total = value.downloadBytesPerSecond + value.uploadBytesPerSecond
  if (!Number.isFinite(total) || total < 0) return
  const previous = samples.value[samples.value.length - 1]
  if (previous === total) return
  samples.value = [...samples.value.slice(-(sampleLimit - 1)), total]
}, { immediate: true })

const peak = computed(() => Math.max(1, ...samples.value))
const sparkline = computed(() => samples.value.map((value, index) => {
  const x = samples.value.length <= 1 ? 0 : (index / (samples.value.length - 1)) * 100
  const y = 32 - (value / peak.value) * 28
  return `${x.toFixed(2)},${y.toFixed(2)}`
}).join(' '))
const showLine = computed(() => samples.value.length > 1)
</script>

<template>
  <section class="live-throughput" :aria-label="t('memberNodes.bandwidthGroup')">
    <div class="live-throughput__rates">
      <div
        v-for="rate in rates"
        :key="rate.key"
        class="live-throughput__rate"
        :class="{ 'live-throughput__rate--hero': rate.hero }"
        :data-metric="rate.key"
      >
        <span class="live-throughput__label"><UIcon :name="rate.icon" aria-hidden="true" /><span>{{ t(rate.labelKey) }}</span></span>
        <span class="live-throughput__value"><MemberMetricValue :value="rate.value" :unit="rate.unit" /></span>
      </div>
    </div>
    <div class="live-throughput__spark" aria-hidden="true" :data-live="showLine">
      <svg viewBox="0 0 100 36" preserveAspectRatio="none" focusable="false">
        <polyline v-if="showLine" :points="sparkline" />
      </svg>
      <span v-if="showLine && !reducedMotion" class="live-throughput__pulse" />
    </div>
  </section>
</template>

<style scoped>
.live-throughput { display: grid; gap: .45rem; min-width: 0; }
.live-throughput__rates { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: .55rem; }
.live-throughput__rate { display: grid; min-width: 0; gap: .28rem; padding-inline: .05rem; }
.live-throughput__rate + .live-throughput__rate { padding-inline-start: .8rem; border-inline-start: 1px solid var(--line); }
.live-throughput__label { display: inline-flex; align-items: center; gap: .3rem; min-width: 0; color: var(--text-faint); font-size: .69rem; line-height: 1.3; }
.live-throughput__label :deep(.iconify) { flex: 0 0 auto; color: var(--text-muted); font-size: .85rem; }
.live-throughput__label > span { min-width: 0; overflow-wrap: anywhere; }
.live-throughput__rate--hero .live-throughput__label :deep(.iconify) { color: var(--accent); }
.live-throughput__value { color: var(--text); min-width: 0; font-size: 1.28rem; font-weight: 600; line-height: 1.15; }
.live-throughput__rate--hero .live-throughput__value :deep(.member-metric-value__unit) { color: var(--text-faint); }
.live-throughput__rate:not(.live-throughput__rate--hero) .live-throughput__value { font-size: 1.02rem; }
.live-throughput__spark { position: relative; height: 1.5rem; margin-top: .05rem; overflow: hidden; }
.live-throughput__spark svg { display: block; width: 100%; height: 100%; overflow: visible; }
.live-throughput__spark polyline { fill: none; stroke: color-mix(in srgb, var(--accent) 55%, transparent); stroke-width: 1.25; vector-effect: non-scaling-stroke; stroke-linejoin: round; stroke-linecap: round; }
.live-throughput__pulse { position: absolute; top: .2rem; right: 0; width: .3rem; height: .3rem; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 40%, transparent); animation: live-throughput-pulse 2.4s ease-out infinite; }
.live-throughput__spark::after { content: ''; position: absolute; inset-inline: 0; bottom: 0; border-bottom: 1px solid var(--line); }
@keyframes live-throughput-pulse {
  0% { opacity: .4; box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 30%, transparent); }
  55% { opacity: 1; box-shadow: 0 0 0 .35rem color-mix(in srgb, var(--accent) 0%, transparent); }
  100% { opacity: .4; box-shadow: 0 0 0 0 color-mix(in srgb, var(--accent) 0%, transparent); }
}
@container live-values (max-width: 300px) {
  .live-throughput__rates { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .live-throughput__rate:last-child { grid-column: 1 / -1; padding-inline-start: .05rem; border-inline-start: 0; }
}
@media (prefers-reduced-motion: reduce) {
  .live-throughput__pulse { animation: none; }
}
</style>
