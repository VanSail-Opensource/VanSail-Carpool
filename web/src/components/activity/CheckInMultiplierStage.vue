<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'

import { useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'
import CheckInDice from './CheckInDice.vue'
import type { DiceFace } from './checkInDice'

const props = defineProps<{
  face: DiceFace
  baseMinor: string
  finalMinor: string
  boostCount: number
  reducedMotion: boolean
}>()

const { t } = useI18n()

const multiplier = computed(() => (
  props.boostCount % 2 === 0
    ? String(props.boostCount / 2)
    : `${Math.floor(props.boostCount / 2)}.5`
))

const currentMinor = shallowRef(props.reducedMotion ? props.finalMinor : props.baseMinor)
const surging = shallowRef(props.reducedMotion)
let frameId: number | undefined
let startTimer: ReturnType<typeof globalThis.setTimeout> | undefined

function parseMinor(value: string): bigint {
  try {
    return BigInt(value)
  } catch {
    return 0n
  }
}

const displayedAmount = computed(() => formatMemberMoney({
  currency: 'TXB',
  minor: currentMinor.value,
  display: '',
}))

const baseAmount = computed(() => formatMemberMoney({
  currency: 'TXB',
  minor: props.baseMinor,
  display: '',
}))

onMounted(() => {
  if (props.reducedMotion) return
  const from = parseMinor(props.baseMinor)
  const to = parseMinor(props.finalMinor)
  const delta = to - from
  startTimer = globalThis.setTimeout(() => {
    surging.value = true
    if (delta === 0n) {
      currentMinor.value = props.finalMinor
      return
    }
    const duration = 680
    const started = globalThis.performance.now()
    const step = (now: number) => {
      const progress = Math.min(1, (now - started) / duration)
      const eased = 1 - Math.pow(1 - progress, 3)
      const scaled = BigInt(Math.round(eased * 1000))
      currentMinor.value = (from + (delta * scaled) / 1000n).toString()
      if (progress < 1) {
        frameId = globalThis.requestAnimationFrame(step)
      } else {
        currentMinor.value = props.finalMinor
        frameId = undefined
      }
    }
    frameId = globalThis.requestAnimationFrame(step)
  }, 240)
})

onScopeDispose(() => {
  if (startTimer !== undefined) globalThis.clearTimeout(startTimer)
  if (frameId !== undefined) globalThis.cancelAnimationFrame(frameId)
})
</script>

<template>
  <div class="multiplier-stage" :class="{ 'multiplier-stage--surging': surging, 'multiplier-stage--reduced': reducedMotion }" role="status" aria-live="polite">
    <span class="multiplier-stage__halo" aria-hidden="true" />
    <CheckInDice
      phase="revealed"
      :face="face"
      :reduced-motion="reducedMotion"
      compact
      :label="t('activity.dice.ariaRolled', { face })"
    />
    <div class="multiplier-stage__card">
      <span class="multiplier-stage__sheen" aria-hidden="true" />
      <span class="multiplier-stage__chip">
        <UIcon name="i-ph-lightning-fill" aria-hidden="true" />
        {{ t('activity.dice.multiplierChip', { multiplier }) }}
      </span>
      <strong class="multiplier-stage__amount">+{{ displayedAmount }}</strong>
      <small class="multiplier-stage__base">{{ t('activity.dice.boostBreakdown', { base: baseAmount, multiplier }) }}</small>
    </div>
    <p class="multiplier-stage__label">{{ t('activity.dice.multiplyingHint', { multiplier }) }}</p>
  </div>
</template>

<style scoped>
.multiplier-stage { position: relative; display: grid; justify-items: center; gap: 0.72rem; padding: 0.75rem 0.5rem 0.45rem; text-align: center; }
.multiplier-stage__halo { position: absolute; inset: 0.25rem 12%; border-radius: 999px; pointer-events: none; opacity: 0; background: radial-gradient(65% 65% at 50% 50%, rgb(242 207 128 / 0.26), transparent 72%); transform: scale(0.76); transition: opacity 280ms ease-out, transform 420ms cubic-bezier(0.16, 1, 0.3, 1); }
.multiplier-stage--surging .multiplier-stage__halo { opacity: 1; transform: scale(1.06); }
.multiplier-stage__card { position: relative; overflow: hidden; display: grid; justify-items: center; gap: 0.3rem; min-width: min(100%, 15.5rem); padding: 0.72rem 1.05rem; border-radius: var(--radius-inner, 12px); border: 1px solid rgb(232 200 130 / 0.48); background: radial-gradient(110% 90% at 50% 0%, rgb(255 224 146 / 0.16), transparent 62%), var(--surface-raised); box-shadow: 0 14px 34px -14px rgb(0 0 0 / 0.65), inset 0 1px 0 rgb(255 246 214 / 0.22); }
.multiplier-stage__sheen { position: absolute; inset-block: 0; inset-inline-start: -45%; width: 42%; pointer-events: none; opacity: 0; background: linear-gradient(108deg, transparent 0%, rgb(255 244 204 / 0.36) 50%, transparent 100%); transform: skewX(-20deg); }
.multiplier-stage--surging:not(.multiplier-stage--reduced) .multiplier-stage__sheen { animation: mult-sheen 680ms cubic-bezier(0.16, 1, 0.3, 1) both; }
.multiplier-stage__chip { display: inline-flex; align-items: center; gap: 0.28rem; padding: 0.16rem 0.6rem; border-radius: 999px; border: 1px solid rgb(242 207 128 / 0.56); background: rgb(242 207 128 / 0.18); color: #ffe7ad; font: 700 0.78rem var(--font-mono); font-variant-numeric: tabular-nums; }
.multiplier-stage:not(.multiplier-stage--reduced) .multiplier-stage__chip { animation: mult-chip-pop 320ms cubic-bezier(0.16, 1, 0.3, 1) both; }
.multiplier-stage__amount { color: #fff4d4; font: 700 1.42rem var(--font-mono); letter-spacing: -0.025em; font-variant-numeric: tabular-nums; transition: transform 240ms cubic-bezier(0.16, 1, 0.3, 1); }
.multiplier-stage--surging:not(.multiplier-stage--reduced) .multiplier-stage__amount { transform: scale(1.06); }
.multiplier-stage__base { color: var(--text-muted); font-size: 0.75rem; font-variant-numeric: tabular-nums; }
.multiplier-stage__label { margin: 0; color: var(--text-muted); font-size: 0.84rem; }
@keyframes mult-chip-pop { 0% { opacity: 0; transform: translateY(6px) scale(0.76); } 100% { opacity: 1; transform: none; } }
@keyframes mult-sheen { 0% { opacity: 0; transform: translateX(0) skewX(-20deg); } 25% { opacity: 1; } 100% { opacity: 0; transform: translateX(460%) skewX(-20deg); } }
@media (prefers-reduced-motion: reduce) {
  .multiplier-stage__halo, .multiplier-stage__sheen { display: none; }
  .multiplier-stage__amount, .multiplier-stage__chip { animation: none; transition: none; transform: none; }
}
</style>
