<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { computed, onMounted, shallowRef } from 'vue'
import { advancedApi, type AbuseBreakdownView } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import ShieldHeroScene from '@/components/advanced/ShieldHeroScene.vue'
import { abuseTierMeta } from '@/components/dashboard/liveMetricItems'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

interface BreakdownRow {
  key: string
  label: string
  raw: number
  threshold: number
  phi: number | null
  integer?: boolean
}

interface RawSnapshot {
  unique_ips?: number
  unique_ports?: number
  risk_port_hits?: number
  short_conn_ratio?: number
  dial_fail_ratio?: number
  nosni_ratio?: number
  conn_rate?: number
  active_conns?: number
  upload_ratio?: number
}

interface BreakdownSnapshot {
  raw?: RawSnapshot
  phi?: number[]
  logit?: number
  gamma?: number
  r_inst?: number
  score_prev?: number
  score_curr?: number
  alpha_used?: number
  sample_attempts?: number
  hard_rule_triggered?: string
}

const featureSpecs: Array<{ key: keyof RawSnapshot; index: number; logScaled: boolean; integer?: boolean }> = [
  { key: 'unique_ips', index: 0, logScaled: true, integer: true },
  { key: 'unique_ports', index: 1, logScaled: true, integer: true },
  { key: 'short_conn_ratio', index: 2, logScaled: false },
  { key: 'dial_fail_ratio', index: 3, logScaled: false },
  { key: 'nosni_ratio', index: 4, logScaled: false },
  { key: 'conn_rate', index: 5, logScaled: true },
  { key: 'active_conns', index: 6, logScaled: true, integer: true },
  { key: 'upload_ratio', index: 7, logScaled: false },
]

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
const snapshot = computed(() => (activeNode.value?.snapshot ?? {}) as BreakdownSnapshot)
const engineOff = computed(() => view.value?.policy?.mode === 'off')
const hero = computed(() => abuseTierMeta(view.value?.maxScore, view.value?.maxTier, activeNode.value?.nodeName))

const rows = computed<BreakdownRow[]>(() => {
  const raw = snapshot.value.raw ?? {}
  const phiList = Array.isArray(snapshot.value.phi) ? snapshot.value.phi : []
  const policyFeatures = Array.isArray(view.value?.policy?.features)
    ? (view.value?.policy?.features as Array<{ threshold?: number }>)
    : []
  const featureRows: BreakdownRow[] = featureSpecs.map(({ key, index, logScaled, integer }) => {
    const rawThreshold = policyFeatures[index]?.threshold ?? 0
    return {
      key,
      label: t(`advanced.abuseScore.metrics.${key}`),
      raw: Number(raw[key] ?? 0),
      threshold: logScaled ? Math.expm1(rawThreshold) : rawThreshold,
      phi: Number(phiList[index] ?? 0),
      integer,
    }
  })
  featureRows.push({
    key: 'risk_port_hits',
    label: t('advanced.abuseScore.metrics.risk_port_hits'),
    raw: Number(raw.risk_port_hits ?? 0),
    threshold: 50,
    phi: null,
    integer: true,
  })
  return featureRows
})

const formatNum = (value: number | undefined, digits = 3): string => Number(value ?? 0).toFixed(digits)

onMounted(() => void load())
</script>

<template>
  <div class="page breakdown-page">
    <AdvancedFeatureHero :tone="hero.tone === 'amber' ? 'amber' : hero.tone === 'orange' ? 'orange' : hero.tone === 'red' ? 'red' : hero.tone === 'darkred' ? 'darkred' : 'success'">
      <template #badge><UBadge variant="subtle">{{ t(hero.labelKey) }}</UBadge></template>
      <template #title><h1>{{ t('advanced.abuseScore.breakdownTitle') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.abuseScore.breakdownSubtitle') }}</p></template>
      <template #actions>
        <div class="flex items-center gap-2 flex-wrap">
          <UButton variant="soft" color="neutral" size="xs" icon="i-ph-arrow-clockwise" :loading="loading" :label="t('common.refresh')" @click="load" />
          <template v-if="view?.nodes.length">
            <UButton v-for="item in view.nodes" :key="item.nodeName" size="xs" :color="item.nodeName === activeNode?.nodeName ? 'primary' : 'neutral'" :variant="item.nodeName === activeNode?.nodeName ? 'solid' : 'soft'" :label="item.nodeName" @click="selectedNode = item.nodeName" />
          </template>
        </div>
      </template>
      <template #visual><ShieldHeroScene scene="abuse" :score="view?.maxScore ?? 0" /></template>
    </AdvancedFeatureHero>

    <LoadingPlaceholder v-if="loading && !view" variant="form" :rows="5" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <UAlert v-if="engineOff" color="neutral" variant="soft" icon="i-ph-pause-circle" :title="t('advanced.abuseScore.engineOffNotice')" />

    <template v-if="view">
      <p v-if="!view.nodes.length" class="text-sm text-muted">{{ t('advanced.abuseScore.noNodes') }}</p>
      <template v-else>
        <div class="bd-table-wrap">
          <UTable :data="rows" :columns="columns" class="bd-table" role="region" tabindex="0" :aria-label="t('advanced.abuseScore.breakdownTitle')">
            <template #raw-cell="{ row }">
              <span class="font-mono tabular-nums">{{ row.original.raw.toFixed(row.original.integer ? 0 : 2) }}</span>
            </template>
            <template #threshold-cell="{ row }">
              <span class="font-mono tabular-nums">{{ row.original.threshold.toFixed(row.original.integer ? 0 : 2) }}</span>
            </template>
            <template #phi-cell="{ row }">
              <div class="phi-cell">
                <span class="phi-bar" aria-hidden="true"><i :style="{ transform: `scaleX(${Math.min(1, Math.max(0, Math.abs(row.original.phi ?? 0)))})` }" /></span>
                <span class="font-mono tabular-nums">{{ row.original.phi === null ? '—' : row.original.phi.toFixed(3) }}</span>
              </div>
            </template>
          </UTable>
        </div>

        <section class="bd-formula">
          <div class="flex items-center justify-between gap-2 flex-wrap">
            <h2>{{ t('advanced.abuseScore.formulaTitle') }}</h2>
            <span class="text-xs font-mono text-muted">{{ t('advanced.abuseScore.sampleAttempts', { count: snapshot.sample_attempts ?? 0 }) }}</span>
          </div>
          <p v-if="snapshot.hard_rule_triggered" class="text-xs font-mono text-warning">
            {{ t('advanced.abuseScore.hardRule', { rule: snapshot.hard_rule_triggered }) }}
          </p>
          <ol>
            <li>{{ t('advanced.abuseScore.stepLogit') }} = {{ formatNum(snapshot.logit) }}</li>
            <li>{{ t('advanced.abuseScore.stepGamma') }} = {{ formatNum(snapshot.gamma) }}</li>
            <li>{{ t('advanced.abuseScore.stepInst') }} = {{ formatNum(snapshot.r_inst) }}</li>
            <li>{{ t('advanced.abuseScore.stepEwma') }} = {{ formatNum(snapshot.score_curr) }} (α={{ formatNum(snapshot.alpha_used) }}, prev={{ formatNum(snapshot.score_prev) }})</li>
          </ol>
        </section>
      </template>
    </template>
  </div>
</template>

<style scoped>
.breakdown-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.bd-table-wrap { overflow-x: auto; border: 1px solid var(--line); border-radius: 16px; background: var(--surface-raised); }
.bd-table :deep(th), .bd-table :deep(td) { padding: .6rem .55rem; font-size: .78rem; }
.phi-cell { display: flex; align-items: center; gap: .35rem; min-width: 3.8rem; }
.phi-bar { display: block; flex: 1; height: .3rem; border-radius: 999px; background: color-mix(in srgb, var(--line) 85%, transparent); overflow: hidden; min-width: 1.5rem; }
@media (max-width: 480px) { .phi-bar { display: none; } .bd-table :deep(th), .bd-table :deep(td) { padding: .55rem .42rem; font-size: .74rem; } }
.phi-bar > i { display: block; width: 100%; height: 100%; transform-origin: left center; background: var(--accent); transition: transform 320ms cubic-bezier(0.2, 0, 0, 1); }
.bd-formula { display: grid; gap: .5rem; padding: 1rem; border: 1px solid var(--line); border-radius: 16px; background: var(--surface-raised); }
.bd-formula h2 { margin: 0; font-size: .95rem; font-weight: 650; }
.bd-formula ol { margin: 0; padding-inline-start: 1.2rem; display: grid; gap: .35rem; font-family: var(--font-mono); font-size: .8rem; color: var(--text-muted); }
</style>
