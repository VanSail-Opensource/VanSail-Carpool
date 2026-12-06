<script setup lang="ts">
import { computed } from 'vue'
import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import MemberMetricValue from './MemberMetricValue.vue'
import { buildBandwidthTiles, type BandwidthTile } from './liveMetricItems'

const props = defineProps<{ metrics: DeepReadonly<XNodeUserMetrics> | null }>()
const { t } = useI18n()
const rates = computed<BandwidthTile[]>(() => buildBandwidthTiles(props.metrics, t))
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
        <span class="live-throughput__value"><MemberMetricValue :value="rate.value" :unit="rate.unit" :numeric="rate.raw" /></span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.live-throughput { min-width: 0; }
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
@container live-values (max-width: 300px) {
  .live-throughput__rates { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .live-throughput__rate:last-child { grid-column: 1 / -1; padding-inline-start: .05rem; border-inline-start: 0; }
}
</style>
