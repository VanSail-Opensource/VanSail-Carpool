<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import LiveThroughput from './LiveThroughput.vue'
import MemberMetricValue from './MemberMetricValue.vue'
import { buildCapacityTiles, type CapacityTile } from './liveMetricItems'

const props = defineProps<{ metrics: DeepReadonly<XNodeUserMetrics> | null }>()
const { t } = useI18n()
const capacities = computed(() => buildCapacityTiles(props.metrics))
const hasLimits = computed(() => capacities.value.some(item => item.limit > 0))

type Trend = { direction: 'up' | 'down'; delta: number }
const trends = shallowRef<Partial<Record<CapacityTile['key'], Trend>>>({})
const rows = computed(() => capacities.value.map(item => ({ ...item, trend: trends.value[item.key] ?? null })))
const counts = computed(() => Object.fromEntries(capacities.value.map(item => [item.key, item.numeric])) as Record<CapacityTile['key'], number | null>)
let trendTimer: ReturnType<typeof globalThis.setTimeout> | undefined

// Direction is only meaningful for discrete counts; bandwidth values already
// settle through MemberMetricValue. The chip retires quickly so it remains a
// change cue instead of permanent decoration.
watch(counts, (next, previous) => {
  if (trendTimer !== undefined) globalThis.clearTimeout(trendTimer)
  const updated: Partial<Record<CapacityTile['key'], Trend>> = {}
  for (const key of Object.keys(next) as CapacityTile['key'][]) {
    const before = previous?.[key] ?? null
    const after = next[key] ?? null
    if (before == null || after == null || before === after) continue
    updated[key] = { direction: after > before ? 'up' : 'down', delta: Math.abs(after - before) }
  }
  trends.value = updated
  if (Object.keys(updated).length) trendTimer = globalThis.setTimeout(() => { trends.value = {} }, 2400)
}, { flush: 'post' })
onScopeDispose(() => {
  if (trendTimer !== undefined) globalThis.clearTimeout(trendTimer)
})

function trendLabel(trend: Trend): string {
  return t(trend.direction === 'up' ? 'memberNodes.trendUp' : 'memberNodes.trendDown', { delta: trend.delta })
}

function limitText(row: (typeof rows.value)[number]): string {
  return t('memberNodes.limitProgress', {
    label: t(row.labelKey),
    value: row.value ?? t('common.notAvailable'),
    limit: row.limit,
  })
}
</script>

<template>
  <div class="member-live-values">
    <LiveThroughput :metrics="metrics" />
    <section v-if="hasLimits" class="live-limits" :aria-label="t('memberNodes.capacityGroup')">
      <div
        v-for="row in rows"
        :key="row.key"
        class="live-limit"
        :class="{ 'live-limit--exceeded': row.exceeded }"
        :data-metric="row.key"
        :data-level="row.level"
      >
        <div class="live-limit__row">
          <span class="live-limit__label"><UIcon :name="row.icon" aria-hidden="true" /><span>{{ t(row.labelKey) }}</span></span>
          <span class="live-limit__reading">
            <span><strong>{{ row.value ?? t('common.notAvailable') }}</strong><small v-if="row.limit > 0">/ {{ row.limit }}</small></span>
            <span v-if="row.percent != null" class="live-limit__percent">{{ row.percent }}%</span>
            <span
              v-if="row.trend"
              class="live-limit__trend"
              :class="`live-limit__trend--${row.trend.direction}`"
              role="img"
              :aria-label="trendLabel(row.trend)"
            >
              <UIcon :name="row.trend.direction === 'up' ? 'i-ph-arrow-up' : 'i-ph-arrow-down'" aria-hidden="true" />{{ row.trend.delta }}
            </span>
          </span>
        </div>
        <div
          v-if="row.limit > 0"
          class="live-limit__meter"
          role="progressbar"
          :aria-label="t(row.labelKey)"
          :aria-valuenow="row.numeric ?? undefined"
          aria-valuemin="0"
          :aria-valuemax="row.limit"
          :aria-valuetext="limitText(row)"
        >
          <span :style="{ transform: `scaleX(${row.ratio})` }" />
        </div>
      </div>
    </section>
    <dl v-else class="live-counts" :aria-label="t('memberNodes.capacityGroup')">
      <div v-for="row in rows" :key="row.key" class="live-counts__item" :data-metric="row.key">
        <dt><UIcon :name="row.icon" aria-hidden="true" /><span>{{ t(row.labelKey) }}</span></dt>
        <dd>
          <MemberMetricValue :value="row.value" />
          <span
            v-if="row.trend"
            class="live-limit__trend"
            :class="`live-limit__trend--${row.trend.direction}`"
            role="img"
            :aria-label="trendLabel(row.trend)"
          >
            <UIcon :name="row.trend.direction === 'up' ? 'i-ph-arrow-up' : 'i-ph-arrow-down'" aria-hidden="true" />{{ row.trend.delta }}
          </span>
        </dd>
      </div>
    </dl>
  </div>
</template>

<style scoped>
.member-live-values { container: live-values / inline-size; display: grid; gap: .72rem; min-width: 0; }
.live-limits { display: grid; gap: .62rem; padding-top: .72rem; border-top: 1px solid var(--line); }
.live-limit { display: grid; gap: .3rem; min-width: 0; }
.live-limit__row { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-width: 0; }
.live-limit__label { display: inline-flex; align-items: center; gap: .34rem; min-width: 0; color: var(--text-muted); font-size: .73rem; line-height: 1.3; }
.live-limit__label :deep(.iconify) { flex: 0 0 auto; color: var(--text-faint); font-size: .88rem; }
.live-limit__label > span { min-width: 0; overflow-wrap: anywhere; }
.live-limit__reading { display: inline-flex; flex: 0 0 auto; align-items: center; gap: .38rem; color: var(--text); font-variant-numeric: tabular-nums; }
.live-limit__reading strong { font: 600 .95rem var(--font-mono); }
.live-limit__reading small { color: var(--text-faint); font: .68rem var(--font-mono); }
.live-limit__percent { color: var(--text-faint); font: 600 .64rem var(--font-mono); }
.live-limit[data-level='warn'] .live-limit__percent,
.live-limit[data-level='warn'] .live-limit__label,
.live-limit[data-level='warn'] .live-limit__label :deep(.iconify) { color: var(--warning); }
.live-limit[data-level='critical'] .live-limit__percent,
.live-limit[data-level='critical'] .live-limit__label,
.live-limit[data-level='critical'] .live-limit__label :deep(.iconify) { color: var(--danger); }
.live-limit__trend { display: inline-flex; align-items: center; gap: .05rem; padding: .06rem .26rem .06rem .18rem; border-radius: 999px; font: 600 .64rem var(--font-mono); line-height: 1.25; }
.live-limit__trend :deep(.iconify) { font-size: .72rem; }
.live-limit__trend--up { color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, transparent); animation: live-trend-in 360ms var(--ease-out) both; }
.live-limit__trend--down { color: var(--text-muted); background: color-mix(in srgb, var(--text-muted) 10%, transparent); animation: live-trend-in 360ms var(--ease-out) both; }
.live-limit__meter { height: .32rem; overflow: hidden; border-radius: 999px; background: var(--line); }
.live-limit__meter > span { display: block; width: 100%; height: 100%; transform-origin: left; border-radius: inherit; background: var(--accent); transition: transform 360ms var(--ease-out), background-color 200ms var(--ease-out); }
.live-limit[data-level='warn'] .live-limit__meter > span { background: var(--warning); }
.live-limit[data-level='critical'] .live-limit__meter > span { background: var(--danger); }
.live-counts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: .55rem; margin: 0; padding-top: .62rem; border-top: 1px solid var(--line); }
.live-counts__item { display: grid; min-width: 0; gap: .2rem; }
.live-counts__item dt { display: inline-flex; align-items: center; gap: .28rem; min-width: 0; color: var(--text-faint); font-size: .66rem; line-height: 1.3; }
.live-counts__item dt :deep(.iconify) { flex: 0 0 auto; color: var(--text-muted); font-size: .82rem; }
.live-counts__item dt > span { min-width: 0; overflow-wrap: anywhere; }
.live-counts__item dd { display: flex; align-items: center; gap: .35rem; margin: 0; font-size: 1rem; font-weight: 600; }
@keyframes live-trend-in {
  from { opacity: 0; transform: translateY(-3px); }
  to { opacity: 1; transform: none; }
}
@container live-values (max-width: 300px) {
  .live-counts { grid-template-columns: 1fr; gap: .32rem; }
  .live-counts__item { grid-template-columns: minmax(0, 1fr) auto; align-items: center; }
  .live-counts__item dd { justify-content: flex-end; }
}
@media (prefers-reduced-motion: reduce) {
  .live-limit__meter > span { transition: none; }
  .live-limit__trend { animation: none; }
}
</style>
