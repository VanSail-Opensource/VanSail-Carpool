<script setup lang="ts">
import { computed } from 'vue'
import type { HourlySquad } from '@/api/hourly'
import { useI18n } from '@/i18n'
import { hourlyRequiredHours } from './hourlyHours'

const props = defineProps<{
  squads: readonly HourlySquad[]
  activationHours: number
}>()
const { t } = useI18n()

const activeCount = computed(() => props.squads.filter(
  (item) => item.enrollment?.status === 'active' || item.enrollment?.status === 'preparing',
).length)
const minHours = computed(() => {
  const values = props.squads
    .map((item) => hourlyRequiredHours(item.offer, props.activationHours))
    .filter((hours) => hours > 0)
  return values.length ? Math.min(...values) : props.activationHours
})
</script>

<template>
  <section class="hourly-summary" :aria-label="t('hourly.summary.label')">
    <div class="hourly-summary__top">
      <span class="hourly-summary__eyebrow"><span class="hourly-summary__dot" aria-hidden="true" />{{ t('hourly.summary.label') }}</span>
    </div>
    <div class="hourly-summary__grid">
      <div class="hourly-summary__metric">
        <span class="hourly-summary__label"><UIcon name="i-ph-lightning" aria-hidden="true" />{{ t('hourly.summary.active') }}</span>
        <strong :class="{ 'is-live': activeCount > 0 }">{{ activeCount }}</strong>
      </div>
      <div class="hourly-summary__metric">
        <span class="hourly-summary__label"><UIcon name="i-ph-stack" aria-hidden="true" />{{ t('hourly.summary.offers') }}</span>
        <strong>{{ squads.length }}</strong>
      </div>
      <div class="hourly-summary__metric hourly-summary__metric--window">
        <span class="hourly-summary__label"><UIcon name="i-ph-clock-countdown" aria-hidden="true" />{{ t('hourly.summary.minWindow') }}</span>
        <strong>{{ t('hourly.summary.hoursValue', { hours: minHours }) }}</strong>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hourly-summary {
  display: grid;
  gap: .65rem;
  padding: .9rem 1.05rem;
  border: 1px solid var(--accent-line);
  border-radius: var(--radius-panel);
  background: radial-gradient(85% 95% at 0% 0%, color-mix(in srgb, var(--accent) 11%, transparent), transparent 68%), var(--surface);
}
.hourly-summary__top { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .45rem .7rem; min-width: 0; }
.hourly-summary__eyebrow { display: inline-flex; align-items: center; gap: .42rem; color: var(--text-muted); font: 600 .75rem var(--font-mono); letter-spacing: .05em; text-transform: uppercase; }
.hourly-summary__dot { width: .42rem; height: .42rem; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent); }
.hourly-summary__grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); border: 1px solid color-mix(in srgb, var(--line) 80%, transparent); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); overflow: hidden; }
.hourly-summary__metric { display: grid; gap: .25rem; min-width: 0; padding: .72rem .85rem; }
.hourly-summary__metric + .hourly-summary__metric { border-inline-start: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
.hourly-summary__label { display: inline-flex; align-items: center; gap: .32rem; color: var(--text-muted); font-size: .75rem; line-height: 1.3; }
.hourly-summary__label :deep(.iconify) { color: var(--accent); font-size: .92rem; flex: none; }
.hourly-summary__metric strong { color: var(--text-strong); font: 650 1.22rem var(--font-mono); line-height: 1.18; letter-spacing: -.02em; font-variant-numeric: tabular-nums; }
.hourly-summary__metric strong.is-live { color: var(--success); }
@media (max-width: 520px) {
  .hourly-summary { padding: .85rem .9rem; }
  .hourly-summary__grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .hourly-summary__metric { padding: .65rem .72rem; }
  .hourly-summary__metric--window { grid-column: 1 / -1; border-inline-start: 0; border-top: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
}
</style>
