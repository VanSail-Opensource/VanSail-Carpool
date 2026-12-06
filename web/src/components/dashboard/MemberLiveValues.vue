<script setup lang="ts">
import { computed } from 'vue'
import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import MemberMetricValue from './MemberMetricValue.vue'
import { buildBandwidthTiles, buildCapacityTiles } from './liveMetricItems'

const props = defineProps<{ metrics: DeepReadonly<XNodeUserMetrics> | null }>()
const { t } = useI18n()
const rates = computed(() => buildBandwidthTiles(props.metrics, t))
const capacities = computed(() => buildCapacityTiles(props.metrics))
</script>

<template>
  <div class="member-live-values">
    <dl class="member-live-values__rates" role="group" :aria-label="t('memberNodes.bandwidthGroup')">
      <div
        v-for="rate in rates"
        :key="rate.key"
        class="live-tile"
        :class="{ 'live-tile--hero': rate.hero }"
        :data-metric="rate.key"
      >
        <dt><UIcon :name="rate.icon" aria-hidden="true" /><span>{{ t(rate.labelKey) }}</span></dt>
        <dd><MemberMetricValue :value="rate.value" :unit="rate.unit" /></dd>
      </div>
    </dl>
    <dl class="member-live-values__connections" role="group" :aria-label="t('memberNodes.capacityGroup')">
      <div
        v-for="item in capacities"
        :key="item.key"
        class="live-tile live-tile--compact"
        :class="{ 'live-tile--exceeded': item.exceeded }"
        :data-metric="item.key"
      >
        <dt><UIcon :name="item.icon" aria-hidden="true" /><span>{{ t(item.labelKey) }}</span></dt>
        <dd><MemberMetricValue :value="item.value" /></dd>
      </div>
    </dl>
    <p class="member-live-values__hint">{{ t('memberNodes.activeConnectionsHint') }}</p>
  </div>
</template>

<style scoped>
.member-live-values { container: live-values / inline-size; display: grid; gap: .75rem; }
.member-live-values__rates, .member-live-values__connections { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .6rem; margin: 0; }
.live-tile { min-width: 0; padding: .7rem .8rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); display: grid; gap: .35rem; align-content: start; }
.live-tile--hero { border-top: 2px solid var(--accent-line); }
.live-tile--exceeded { border-color: color-mix(in srgb, var(--warning) 55%, var(--line)); background: color-mix(in srgb, var(--warning-soft) 40%, var(--surface-raised)); }
.live-tile dt { display: flex; align-items: center; gap: .32rem; color: var(--text-muted); font-size: .74rem; line-height: 1.3; overflow-wrap: anywhere; }
.live-tile dt > :first-child { flex: 0 0 auto; color: var(--accent); }
.live-tile--exceeded dt > :first-child { color: var(--warning); }
.live-tile dd { margin: 0; color: var(--text); font-size: 1.32rem; font-weight: 600; line-height: 1.2; font-variant-numeric: tabular-nums; }
.live-tile--compact dd { font-size: 1.05rem; }
.member-live-values__hint { margin: 0; color: var(--text-faint); font-size: .74rem; line-height: 1.45; }
@container live-values (max-width: 270px) {
  .member-live-values__rates, .member-live-values__connections { grid-template-columns: minmax(0, 1fr); }
}
@container live-values (max-width: 479px) {
  .live-tile[data-metric='totalRate'], .live-tile[data-metric='activeIps'] { grid-column: 1 / -1; }
}
@container live-values (min-width: 480px) {
  .member-live-values__rates, .member-live-values__connections { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
</style>
