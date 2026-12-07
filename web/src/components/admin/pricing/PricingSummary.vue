<script setup lang="ts">
import type { PricingRecord } from '@/api/pricingAnalysis'
import { useI18n } from '@/i18n'
import { pricingMoney } from '@/utils/pricingDisplay'
defineProps<{ value: PricingRecord }>()
const { t } = useI18n()
const periods = [
  { key: 'recordedPeriod', fields: ['netRevenueMinor', 'recordedCostMinor', 'recordedMarginMinor'] },
  { key: 'forecastPeriod', fields: ['forecastRevenueMinor', 'forecastMarginMinor', 'unallocatedDailyCostMinor'] },
] as const
</script>
<template>
  <section class="pricing-summary">
    <div class="pricing-summary__periods">
      <section v-for="period in periods" :key="period.key" class="pricing-summary__period">
        <h3>{{ t(`pricing.${period.key}`) }}</h3>
        <dl>
          <div v-for="field in period.fields" :key="field">
            <dt>{{ t(`pricing.summaryLabels.${field}`) }}</dt>
            <dd>{{ pricingMoney(value[field]) }}</dd>
          </div>
        </dl>
      </section>
    </div>
    <p>{{ t('pricing.financeScope') }}</p>
    <p v-if="typeof value.costNodes === 'number' && typeof value.totalNodes === 'number' && value.costNodes < value.totalNodes">
      {{ t('pricing.costCoverage', { configured: value.costNodes, total: value.totalNodes }) }}
      <UButton to="/admin/xnode" variant="link" color="primary" :label="t('pricing.configureCosts')" />
    </p>
    <p v-if="value.providerPaymentRecords === 0">{{ t('pricing.noProviderPayments') }}</p>
    <p>{{ t('pricing.workerSummary', { pending: String(value.pendingJobs ?? 0), failed: String(value.failedJobs ?? 0), changes: String(value.interventions30 ?? 0), dynamic: String(value.dynamicProducts ?? 0) }) }}</p>
  </section>
</template>
<style scoped>
.pricing-summary__periods { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 2rem; }
.pricing-summary__period { padding-block: 1rem; border-top: 2px solid var(--accent); }
.pricing-summary__period + .pricing-summary__period { border-color: var(--line-strong); }
.pricing-summary h3 { margin: 0 0 .75rem; font-size: .95rem; }
.pricing-summary dl { margin: 0; font-variant-numeric: tabular-nums; }
.pricing-summary dl div { display: flex; justify-content: space-between; align-items: baseline; gap: .8rem; padding: .5rem 0; border-bottom: 1px solid var(--line); }
.pricing-summary dt, .pricing-summary p { color: var(--text-muted); font-size: .85rem; }
.pricing-summary dd { margin: 0; text-align: end; font-weight: 600; overflow-wrap: anywhere; }
.pricing-summary p { line-height: 1.5; }
@media (max-width: 620px) { .pricing-summary__periods { grid-template-columns: minmax(0, 1fr); } }
</style>
