<script setup lang="ts">
import { computed } from 'vue'
import DemoFlow from '@/components/common/DemoFlow.vue'
import DemoStage from '@/components/common/DemoStage.vue'
import DemoWindow from '@/components/common/DemoWindow.vue'
import { between, ease } from '@/components/common/illustrationTimeline'
import { useI18n } from '@/i18n'
import { hourlyDemoState } from './billingDemo'

const props = defineProps<{ step: number; phase: number; reducedMotion: boolean }>()
const { t } = useI18n()
const scenePhase = computed(() => props.reducedMotion ? 1 : props.phase)
const frame = computed(() => hourlyDemoState(props.step, scenePhase.value))
const timeline = computed(() => props.step === 0 ? 0 : props.step === 1 ? .5 * ease(between(scenePhase.value, .1, .7)) : props.step === 3 ? .5 + .5 * ease(between(scenePhase.value, .1, .62)) : props.step >= 2 ? 1 : 0)
const statusKey = computed(() => frame.value.suspended ? 'hourly.status.funding_suspended' : frame.value.enabled ? 'hourly.status.active' : 'payg.demo.notEnabled')
const note = computed(() => props.step === 0 ? 'enableQuote' : props.step === 2 ? 'noTrafficLimit' : props.step === 3 ? 'idleRenewal' : props.step === 4 ? 'noPrepaidRefund' : props.step === 5 ? 'insufficientStop' : 'perSquadFee')
const flowNodes = computed(() => [
  { icon: 'i-ph-wallet-bold', label: t('payg.demo.txb', { value: frame.value.balance }) },
  { icon: 'i-ph-hard-drives-bold', label: t('payg.demo.squad') },
  { icon: 'i-ph-infinity-bold', label: t('payg.demo.fullSpeed') },
])
const activeNode = computed(() => props.step <= 1 ? 0 : props.step === 2 ? 2 : 1)
</script>

<template>
  <DemoStage :description="t('hourly.title')" class="hourly-stage">
    <div class="hourly-scene" data-demo-visual="hourly" :data-demo-frame="`${step}:${phase.toFixed(3)}`" :data-demo-balance="frame.balance" :data-demo-enabled="frame.enabled" :data-demo-suspended="frame.suspended">
      <DemoWindow
        icon="i-ph-clock-bold"
        :title="t('payg.demo.hourlyRate')"
        :status="t(statusKey)"
        :ready="frame.enabled && !frame.suspended"
      >
        <DemoFlow :nodes="flowNodes" :phase="scenePhase" :active="activeNode" :blocked="frame.suspended || (!frame.enabled && step >= 4)" :reduced-motion="reducedMotion" />
        <div class="hourly-scene__receipt">
          <div class="hourly-scene__clock-row">
            <UIcon :name="step === 3 ? 'i-ph-moon-bold' : step === 5 ? 'i-ph-warning-circle-bold' : 'i-ph-clock-bold'" aria-hidden="true" />
            <strong>{{ frame.time }}<small>{{ t('payg.demo.utc') }}</small></strong>
            <span class="hourly-scene__debit" :class="{ 'is-charging': frame.debit !== '0.00' }">
              <UIcon :name="frame.debit !== '0.00' ? 'i-ph-coins-bold' : 'i-ph-shield-check-bold'" aria-hidden="true" />
              {{ t('payg.demo.debit', { value: frame.debit }) }}
            </span>
          </div>
          <div class="hourly-scene__timeline"><i :style="{ transform: `scaleX(${timeline})` }" /><b v-for="index in 3" :key="index" /></div>
          <div class="hourly-scene__ticks"><span>{{ t('payg.demo.minimumPeriod') }}</span><span>{{ t('payg.demo.nextHour') }}</span></div>
        </div>
        <div class="hourly-scene__traffic" :class="{ 'is-active': frame.enabled }">
          <UIcon name="i-ph-infinity-bold" aria-hidden="true" />
          <span>{{ t('payg.demo.unlimitedTraffic') }}</span>
          <span class="hourly-scene__traffic-bar"><i :style="{ transform: `scaleX(${frame.trafficProgress / 100})` }" /></span>
          <strong>{{ t('payg.demo.fullSpeed') }}</strong>
        </div>
        <template #footer>
          <span class="hourly-scene__note"><UIcon name="i-ph-info-bold" aria-hidden="true" /><span>{{ t(`payg.demo.${note}`) }}</span></span>
        </template>
      </DemoWindow>
    </div>
  </DemoStage>
</template>

<style scoped>
.hourly-stage { border: 0; border-radius: 0; background: transparent; }
.hourly-stage :deep(.demo-stage__canvas) { aspect-ratio: auto; min-height: 0; }
.hourly-scene { display: grid; min-width: 0; padding: .7rem .85rem .85rem; }
.hourly-scene__receipt { display: grid; gap: .62rem; padding: .75rem .85rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.hourly-scene__clock-row { display: flex; flex-wrap: wrap; align-items: center; gap: .5rem; min-width: 0; }
.hourly-scene__clock-row > :deep(.iconify) { flex: none; font-size: 1.25rem; color: var(--accent); }
.hourly-scene__clock-row > strong { display: inline-flex; align-items: baseline; gap: .32rem; color: var(--text-strong); font: 650 1.18rem var(--font-mono); font-variant-numeric: tabular-nums; }
.hourly-scene__clock-row small { padding: .08rem .34rem; border-radius: var(--radius-chip, 8px); background: var(--surface); color: var(--text-muted); font-size: .75rem; font-weight: 550; }
.hourly-scene__debit { display: inline-flex; align-items: center; gap: .3rem; margin-inline-start: auto; padding: .16rem .5rem; border-radius: 999px; border: 1px solid var(--line); background: var(--surface); color: var(--text-muted); font: 600 .76rem var(--font-mono); font-variant-numeric: tabular-nums; }
.hourly-scene__debit.is-charging { border-color: color-mix(in srgb, var(--warning) 44%, var(--line)); background: var(--warning-soft); color: var(--warning); }
.hourly-scene__timeline { position: relative; display: flex; justify-content: space-between; align-items: center; height: .36rem; border-radius: 999px; background: var(--line); }
.hourly-scene__timeline > i { position: absolute; inset: 0; border-radius: inherit; background: var(--accent); transform-origin: left; }
.hourly-scene__timeline > b { z-index: 1; width: .44rem; height: .44rem; border-radius: 50%; background: var(--text-muted); border: 1px solid var(--canvas-soft); }
.hourly-scene__ticks { display: flex; flex-wrap: wrap; justify-content: space-between; gap: .35rem .5rem; color: var(--text-muted); font: 550 .75rem var(--font-mono); font-variant-numeric: tabular-nums; }
.hourly-scene__traffic { display: flex; align-items: center; gap: .6rem; min-width: 0; padding: .68rem .85rem; background: var(--canvas-soft); border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); color: var(--text-muted); font-size: .78rem; }
.hourly-scene__traffic > :deep(.iconify) { flex: none; color: var(--accent); font-size: 1.1rem; }
.hourly-scene__traffic.is-active { border-color: color-mix(in srgb, var(--accent) 44%, var(--line)); background: color-mix(in srgb, var(--accent-soft) 35%, var(--canvas-soft)); }
.hourly-scene__traffic-bar { flex: 1; height: .36rem; border-radius: 999px; overflow: hidden; background: var(--line); }
.hourly-scene__traffic-bar > i { display: block; width: 100%; height: 100%; border-radius: inherit; background: var(--accent); transform-origin: left; }
.hourly-scene__traffic > strong { font: 600 .75rem var(--font-mono); color: var(--text-strong); white-space: nowrap; }
.hourly-scene__note { display: inline-flex; justify-content: center; align-items: center; gap: .4rem; color: var(--text-muted); font-size: .76rem; text-align: center; }
.hourly-scene__note > :deep(.iconify) { flex: none; color: var(--accent); }
@media (max-width: 380px) { .hourly-scene { padding: .6rem; } .hourly-scene__clock-row > strong { font-size: 1.04rem; } }
</style>
