<script setup lang="ts">
import type { HourlySquad } from '@/api/hourly'
import { useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'

defineProps<{
  squad: HourlySquad
  hours: number
  minor: string
}>()
const { t } = useI18n()
</script>

<template>
  <div class="hourly-quote-card">
    <div class="hourly-quote-card__head">
      <strong><bdi>{{ squad.squad.name }}</bdi></strong>
      <span class="hourly-quote-card__tag"><UIcon name="i-ph-infinity" aria-hidden="true" />{{ t('hourly.unmeteredTag') }}</span>
    </div>
    <dl class="hourly-quote-card__rows">
      <div><dt>{{ t('hourly.enableSummaryRate') }}</dt><dd>{{ formatMemberMoney(squad.offer.hourlyPrice) }}{{ t('hourly.perHour') }}</dd></div>
      <div><dt>{{ t('hourly.enableSummaryWindow') }}</dt><dd>{{ t('hourly.enableSummaryHours', { hours }) }}</dd></div>
      <div class="hourly-quote-card__total"><dt>{{ t('hourly.enableSummaryTotal') }}</dt><dd>{{ formatMemberMoney({ currency: 'TXB', minor, display: '' }) }}</dd></div>
    </dl>
  </div>
</template>

<style scoped>
.hourly-quote-card { display: grid; gap: .65rem; padding: .85rem .95rem; border: 1px solid var(--accent-line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.hourly-quote-card__head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .45rem; }
.hourly-quote-card__head strong { color: var(--text-strong); font-size: .92rem; font-weight: 650; }
.hourly-quote-card__tag { display: inline-flex; align-items: center; gap: .25rem; padding: .12rem .48rem; border-radius: 999px; background: var(--accent-soft); color: var(--accent-strong); font-size: .75rem; font-weight: 600; }
.hourly-quote-card__rows { display: grid; gap: .45rem; margin: 0; padding-top: .55rem; border-top: 1px solid var(--line); }
.hourly-quote-card__rows > div { display: flex; align-items: baseline; justify-content: space-between; gap: .75rem; font-size: .8rem; }
.hourly-quote-card__rows dt { color: var(--text-muted); }
.hourly-quote-card__rows dd { margin: 0; color: var(--text); font-family: var(--font-mono); font-weight: 600; font-variant-numeric: tabular-nums; }
.hourly-quote-card__total { padding-top: .45rem; border-top: 1px dashed var(--line); }
.hourly-quote-card__total dd { color: var(--accent-strong); font-size: .96rem; font-weight: 700; }
</style>
