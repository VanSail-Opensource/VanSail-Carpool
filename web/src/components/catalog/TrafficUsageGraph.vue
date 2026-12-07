<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'

const props = defineProps<{ usageMiB: number; blocks: number; expired: boolean; phase: number; moving: boolean; reducedMotion: boolean }>()
const { t } = useI18n()
const upload = computed(() => Math.round(props.usageMiB / 4))
const download = computed(() => props.usageMiB - upload.value)
const packet = computed(() => props.reducedMotion ? .5 : props.phase * 2 % 1)
const used = (block: number) => Math.min(1, Math.max(0, (props.usageMiB - (block - 1) * 1024) / 1024))
const bytes = (mib: number) => formatBytes(String(mib * 1024 * 1024))
</script>

<template>
  <div class="traffic-graph" data-demo-graph="traffic">
    <div class="traffic-graph__directions">
      <div class="traffic-graph__dir">
        <span class="traffic-graph__dir-label"><UIcon name="i-ph-upload-simple-bold" aria-hidden="true" />{{ t('payg.demo.upload') }}</span>
        <strong>{{ bytes(upload) }}</strong>
      </div>
      <div class="traffic-graph__dir">
        <span class="traffic-graph__dir-label"><UIcon name="i-ph-download-simple-bold" aria-hidden="true" />{{ t('payg.demo.download') }}</span>
        <strong>{{ bytes(download) }}</strong>
      </div>
      <div class="traffic-graph__dir traffic-graph__dir--total">
        <span class="traffic-graph__dir-label"><UIcon name="i-ph-arrows-down-up-bold" aria-hidden="true" />{{ t('payg.demo.totalUsed') }}</span>
        <strong>{{ bytes(usageMiB) }}</strong>
      </div>
    </div>
    <div class="traffic-graph__flow">
      <UIcon name="i-ph-devices-bold" aria-hidden="true" />
      <i><b v-if="moving" :style="{ transform: `translateX(${packet * 1100}%)` }" /></i>
      <span>{{ bytes(usageMiB) }}</span>
      <i><b v-if="moving" :style="{ transform: `translateX(${packet * 1100}%)` }" /></i>
      <UIcon name="i-ph-hard-drives-bold" aria-hidden="true" />
    </div>
    <div class="traffic-graph__blocks">
      <div v-for="block in 2" :key="block" class="traffic-graph__block" :class="{ 'is-bought': blocks >= block, 'is-expired': expired }">
        <div class="traffic-graph__block-head">
          <span><UIcon :name="blocks >= block ? 'i-ph-check-circle-fill' : 'i-ph-cube-bold'" aria-hidden="true" />{{ t('payg.demo.blockTag', { index: block }) }}</span>
          <small v-if="blocks >= block" class="traffic-graph__debit">{{ t('payg.demo.debit', { value: '1.00' }) }}</small>
          <small v-else>{{ t('payg.demo.blockCapacity') }}</small>
        </div>
        <div class="traffic-graph__bar"><i :style="{ transform: `scaleX(${used(block)})` }" /></div>
      </div>
    </div>
    <div class="traffic-graph__legend"><span><i />{{ t('payg.demo.used') }}</span><span><i />{{ t('payg.demo.credit') }}</span></div>
  </div>
</template>

<style scoped>
.traffic-graph { display: grid; gap: .78rem; min-width: 0; padding: .85rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.traffic-graph__directions { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); border: 1px solid color-mix(in srgb, var(--line) 80%, transparent); border-radius: var(--radius-chip, 8px); background: var(--surface); overflow: hidden; }
.traffic-graph__dir { display: grid; gap: .18rem; padding: .5rem .6rem; min-width: 0; }
.traffic-graph__dir + .traffic-graph__dir { border-inline-start: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
.traffic-graph__dir-label { display: inline-flex; align-items: center; gap: .26rem; color: var(--text-muted); font-size: .75rem; }
.traffic-graph__dir-label :deep(.iconify) { flex: none; color: var(--accent); font-size: .88rem; }
.traffic-graph__dir strong { color: var(--text-strong); font: 600 .86rem var(--font-mono); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.traffic-graph__dir--total strong { color: var(--accent-strong); }
.traffic-graph__flow { display: flex; align-items: center; gap: .5rem; color: var(--accent); }
.traffic-graph__flow > :deep(.iconify) { flex: none; font-size: 1.2rem; }
.traffic-graph__flow > span { flex: none; font: 650 1.15rem var(--font-mono); font-variant-numeric: tabular-nums; letter-spacing: -.03em; color: var(--text-strong); }
.traffic-graph__flow > i { flex: 1; height: 2px; border-radius: 999px; background: var(--line); overflow: hidden; }
.traffic-graph__flow b { display: block; width: 9%; height: 2px; border-radius: 999px; background: var(--accent); }
.traffic-graph__blocks { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .6rem; }
.traffic-graph__block { min-width: 0; padding: .68rem .72rem; border: 1px dashed var(--line); border-radius: var(--radius-chip, 8px); background: var(--surface); color: var(--text-muted); }
.traffic-graph__block-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .25rem .4rem; font: 600 .75rem var(--font-mono); }
.traffic-graph__block-head > span { display: inline-flex; align-items: center; gap: .32rem; }
.traffic-graph__block-head > small { color: var(--text-faint); font-size: .75rem; font-variant-numeric: tabular-nums; }
.traffic-graph__debit { color: var(--warning) !important; font-weight: 650; }
.traffic-graph__block.is-bought { border-style: solid; border-color: color-mix(in srgb, var(--accent) 42%, var(--line)); color: var(--accent-strong); }
.traffic-graph__bar { height: .58rem; margin-top: .55rem; overflow: hidden; border-radius: 999px; background: var(--line); }
.is-bought .traffic-graph__bar { background: var(--accent); }
.traffic-graph__bar > i { display: block; width: 100%; height: 100%; background: var(--text-muted); transform-origin: left; }
.is-expired .traffic-graph__bar { background: var(--line); }
.traffic-graph__legend { display: flex; justify-content: center; gap: 1rem; color: var(--text-muted); font-size: .75rem; }
.traffic-graph__legend > span { display: inline-flex; align-items: center; gap: .32rem; }
.traffic-graph__legend i { width: .45rem; height: .45rem; border-radius: 50%; background: var(--text-muted); }
.traffic-graph__legend > span:last-child i { background: var(--accent); }
@media (max-width: 400px) {
  .traffic-graph { padding: .7rem .65rem; }
  .traffic-graph__directions { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .traffic-graph__dir--total { grid-column: 1 / -1; border-inline-start: 0; border-top: 1px solid color-mix(in srgb, var(--line) 70%, transparent); }
}
</style>
