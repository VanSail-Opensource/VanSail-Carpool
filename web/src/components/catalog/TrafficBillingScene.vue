<script setup lang="ts">
import { computed } from 'vue'
import DemoFlow from '@/components/common/DemoFlow.vue'
import DemoStage from '@/components/common/DemoStage.vue'
import DemoWindow from '@/components/common/DemoWindow.vue'
import { between } from '@/components/common/illustrationTimeline'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { trafficDemoState } from './billingDemo'
import TrafficUsageGraph from './TrafficUsageGraph.vue'

const props = defineProps<{ step: number; phase: number; reducedMotion: boolean }>()
const { t } = useI18n()
const frame = computed(() => trafficDemoState(props.step, props.phase))
const expiry = computed(() => props.step === 7 ? between(props.phase, .06, .62) : props.step > 7 ? 1 : 0)
const bytes = (mib: number) => formatBytes(String(mib * 1024 * 1024))
const contextualKey = computed(() => props.step === 0 ? 'addBalance' : props.step === 6 ? 'separateCredit' : props.step === 8 ? 'reviewCosts' : props.step === 5 ? 'creditKept' : props.step === 7 ? 'noExpiryCharge' : 'uploadDownload')
const flowNodes = computed(() => [
  { icon: 'i-ph-wallet-bold', label: t('payg.demo.txb', { value: frame.value.balance }) },
  { icon: 'i-ph-hard-drives-bold', label: t('payg.demo.node') },
  { icon: 'i-ph-stack-bold', label: bytes(frame.value.creditMiB) },
])
const activeNode = computed(() => props.step === 0 ? 0 : props.step <= 2 ? 1 : 2)
</script>

<template>
  <DemoStage :description="t('payg.title')" class="traffic-stage">
    <div class="traffic-scene" data-demo-visual="traffic" :data-demo-frame="`${step}:${phase.toFixed(3)}`" :data-demo-blocks="frame.blocks" :data-demo-balance="frame.balance">
      <DemoWindow
        icon="i-ph-arrows-down-up"
        :title="t('payg.demo.trafficRate')"
        :status="t(`payg.demo.${frame.connected ? 'connected' : 'ready'}`)"
        :ready="frame.connected"
      >
        <DemoFlow :nodes="flowNodes" :phase="phase" :active="activeNode" :blocked="frame.expired" :reduced-motion="reducedMotion" />
        <TrafficUsageGraph :usage-mi-b="frame.usageMiB" :blocks="frame.blocks" :expired="frame.expired" :phase="phase" :moving="[2, 3, 4].includes(step)" :reduced-motion="reducedMotion" />
        <div class="traffic-scene__credit" :class="{ 'is-expired': frame.expired }">
          <div class="traffic-scene__credit-heading"><span><UIcon name="i-ph-stack-bold" aria-hidden="true" />{{ t('payg.demo.credit') }}</span><strong>{{ bytes(frame.creditMiB) }}</strong></div>
          <div class="traffic-scene__meter"><div :style="{ transform: `scaleX(${frame.creditMiB / 1024})` }" /></div>
          <div class="traffic-scene__expiry"><UIcon :name="frame.expired ? 'i-ph-hourglass-high-bold' : 'i-ph-clock-bold'" aria-hidden="true" /><span>{{ t('payg.demo.creditWindow') }}</span><span v-if="step >= 7" class="traffic-scene__hours">{{ Math.round(expiry * 72) }}{{ t('payg.demo.hoursUnit') }}</span></div>
        </div>
        <template #footer>
          <span class="traffic-scene__context">
            <template v-if="step === 6"><UIcon name="i-ph-hard-drives-bold" aria-hidden="true" /><span>{{ t('payg.demo.nodeB') }}</span><strong>{{ bytes(0) }}</strong><UIcon name="i-ph-not-equals-bold" aria-hidden="true" /><span>{{ t(`payg.demo.${contextualKey}`) }}</span></template>
            <template v-else-if="step === 8"><UIcon name="i-ph-receipt-bold" aria-hidden="true" /><span>{{ t('payg.demo.blocks', { count: frame.blocks }) }}</span><UIcon name="i-ph-equals-bold" aria-hidden="true" /><strong>{{ t('payg.demo.txb', { value: '2.00' }) }}</strong></template>
            <template v-else><UIcon :name="step === 0 ? 'i-ph-plus-circle-bold' : 'i-ph-shield-check-bold'" aria-hidden="true" /><span>{{ t(`payg.demo.${contextualKey}`) }}</span><UIcon v-if="step === 0 && frame.funded" name="i-ph-check-circle-fill" aria-hidden="true" /></template>
          </span>
        </template>
      </DemoWindow>
    </div>
  </DemoStage>
</template>

<style scoped>
.traffic-stage { border: 0; border-radius: 0; background: transparent; }
.traffic-stage :deep(.demo-stage__canvas) { aspect-ratio: auto; min-height: 0; }
.traffic-scene { display: grid; min-width: 0; padding: .7rem .85rem .85rem; }
.traffic-scene__credit { display: grid; gap: .55rem; padding: .75rem .85rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.traffic-scene__credit-heading { display: flex; align-items: center; justify-content: space-between; gap: .5rem; }
.traffic-scene__credit-heading span { display: inline-flex; align-items: center; gap: .36rem; color: var(--text-muted); font-size: .78rem; }
.traffic-scene__credit-heading span :deep(.iconify) { color: var(--accent); font-size: .92rem; }
.traffic-scene__credit-heading strong { color: var(--accent-strong); font: 650 .95rem var(--font-mono); font-variant-numeric: tabular-nums; }
.traffic-scene__meter { height: .44rem; overflow: hidden; border-radius: 999px; background: var(--line); }
.traffic-scene__meter > div { height: 100%; width: 100%; border-radius: inherit; background: var(--accent); transform-origin: left; }
.traffic-scene__expiry { display: flex; align-items: center; gap: .36rem; color: var(--text-muted); font-size: .75rem; }
.traffic-scene__hours { margin-inline-start: auto; font-family: var(--font-mono); font-variant-numeric: tabular-nums; color: var(--warning); font-weight: 600; }
.is-expired .traffic-scene__credit-heading strong { color: var(--text-muted); }
.traffic-scene__context { display: inline-flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: .4rem; color: var(--text-muted); font-size: .76rem; }
.traffic-scene__context > :deep(.iconify) { flex: none; color: var(--accent); }
.traffic-scene__context > strong { color: var(--text-strong); font-family: var(--font-mono); font-weight: 600; font-variant-numeric: tabular-nums; }
@media (max-width: 380px) { .traffic-scene { padding: .6rem; } }
</style>
