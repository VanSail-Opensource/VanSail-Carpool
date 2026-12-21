<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { computed, onMounted, shallowRef } from 'vue'
import { advancedApi, type AbuseBreakdownView } from '@/api/advanced'
import { abuseTierMeta } from '@/components/dashboard/liveMetricItems'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

interface BreakdownRow {
  key: string
  label: string
  raw: number
  threshold: number
  phi: number
}

const { t } = useI18n()
const view = shallowRef<AbuseBreakdownView | null>(null)
const selectedNode = shallowRef('')
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)

const columns = computed<TableColumn<BreakdownRow>[]>(() => [
  { accessorKey: 'label', header: t('advanced.abuseScore.metric') },
  { id: 'raw', header: t('advanced.abuseScore.raw') },
  { id: 'threshold', header: t('advanced.abuseScore.threshold') },
  { id: 'phi', header: t('advanced.abuseScore.contribution') },
])

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const data = await advancedApi.abuseBreakdown()
    view.value = data
    if (!selectedNode.value || !data.nodes.some(n => n.nodeName === selectedNode.value)) {
      selectedNode.value = data.nodes[0]?.nodeName ?? ''
    }
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

const activeNode = computed(() => view.value?.nodes.find(n => n.nodeName === selectedNode.value) ?? view.value?.nodes[0] ?? null)
const hero = computed(() => abuseTierMeta(view.value?.maxScore, view.value?.maxTier, activeNode.value?.nodeName))
const metricKeys = [
  'uniqDstIP1m', 'uniqDstPort1m', 'connRate1m', 'shortConnRatio',
  'udpPortFanout', 'activeConns', 'failedHandshakeRate', 'uploadRatio', 'p2pHits',
] as const

const rows = computed<BreakdownRow[]>(() => {
  const snap = (activeNode.value?.snapshot ?? {}) as Record<string, unknown>
  const raw = (snap.raw ?? {}) as Record<string, number>
  const contrib = (snap.phi ?? {}) as Record<string, number>
  const policyFeatures = ((view.value?.policy ?? {}).features ?? {}) as Record<string, { threshold?: number }>
  return metricKeys.map(key => ({
    key,
    label: t(`advanced.abuseScore.metrics.${key}`),
    raw: raw[key] ?? 0,
    threshold: policyFeatures[key]?.threshold ?? 0,
    phi: contrib[key] ?? 0,
  }))
})

onMounted(() => void load())
</script>

<template>
  <div class="page breakdown-page">
    <header class="page-header flex items-center justify-between gap-3">
      <div>
        <h1>{{ t('advanced.abuseScore.breakdownTitle') }}</h1>
        <p class="text-sm text-muted">{{ t('advanced.abuseScore.breakdownSubtitle') }}</p>
      </div>
      <UButton variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :loading="loading" :aria-label="t('common.refresh')" @click="load" />
    </header>

    <LoadingPlaceholder v-if="loading && !view" variant="form" :rows="5" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />

    <template v-if="view">
      <section class="bd-hero" :data-tone="hero.tone">
        <div class="flex items-baseline justify-between gap-3 flex-wrap">
          <strong class="bd-score">{{ hero.scoreText }}</strong>
          <UBadge variant="subtle">{{ t(hero.labelKey) }}</UBadge>
        </div>
        <div v-if="view.nodes.length" class="flex flex-wrap gap-2">
          <UButton
            v-for="item in view.nodes"
            :key="item.nodeName"
            size="xs"
            :color="item.nodeName === activeNode?.nodeName ? 'primary' : 'neutral'"
            :variant="item.nodeName === activeNode?.nodeName ? 'solid' : 'soft'"
            :label="item.nodeName"
            @click="selectedNode = item.nodeName"
          />
        </div>
      </section>

      <p v-if="!view.nodes.length" class="text-sm text-muted">{{ t('advanced.abuseScore.noNodes') }}</p>
      <template v-else>
        <div class="bd-table-wrap">
          <UTable :data="rows" :columns="columns" class="bd-table" role="region" tabindex="0" :aria-label="t('advanced.abuseScore.breakdownTitle')">
            <template #raw-cell="{ row }">
              <span class="font-mono">{{ Number(row.original.raw).toFixed(2) }}</span>
            </template>
            <template #threshold-cell="{ row }">
              <span class="font-mono">{{ Number(row.original.threshold).toFixed(2) }}</span>
            </template>
            <template #phi-cell="{ row }">
              <span class="font-mono">{{ Number(row.original.phi).toFixed(3) }}</span>
            </template>
          </UTable>
        </div>

        <section class="bd-formula">
          <h2>{{ t('advanced.abuseScore.formulaTitle') }}</h2>
          <ol>
            <li>{{ t('advanced.abuseScore.stepLogit') }}</li>
            <li>{{ t('advanced.abuseScore.stepGamma') }}</li>
            <li>{{ t('advanced.abuseScore.stepInst') }}</li>
            <li>{{ t('advanced.abuseScore.stepEwma') }}</li>
          </ol>
        </section>
      </template>
    </template>
  </div>
</template>

<style scoped>
.breakdown-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: var(--mobile-nav-clearance, 2.5rem); }
.bd-hero { --tier-color: var(--success, #10b981); display: grid; gap: .75rem; padding: 1rem; border-radius: 12px; border: 1px solid color-mix(in srgb, var(--tier-color) 30%, var(--line)); background: color-mix(in srgb, var(--tier-color) 8%, var(--surface-raised)); }
.bd-hero[data-tone='amber'] { --tier-color: #f59e0b; }
.bd-hero[data-tone='orange'] { --tier-color: #f97316; }
.bd-hero[data-tone='red'] { --tier-color: #ef4444; }
.bd-hero[data-tone='darkred'] { --tier-color: #dc2626; }
.bd-score { font: 700 2rem/1 var(--font-mono); color: var(--tier-color); }
.bd-table-wrap { overflow-x: auto; border: 1px solid var(--line); border-radius: 12px; }
.bd-formula { display: grid; gap: .5rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); }
.bd-formula h2 { margin: 0; font-size: .95rem; font-weight: 650; }
.bd-formula ol { margin: 0; padding-inline-start: 1.2rem; display: grid; gap: .35rem; font-family: var(--font-mono); font-size: .8rem; color: var(--text-muted); }
</style>
