<script setup lang="ts">
import { nextTick, onScopeDispose, shallowRef, useTemplateRef, watch } from 'vue'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'

const props = defineProps<{ value: string | null; unit?: string; numeric?: number | null }>()
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const number = useTemplateRef<InstanceType<typeof globalThis.HTMLSpanElement>>('number')
const leaving = useTemplateRef<InstanceType<typeof globalThis.HTMLSpanElement>>('leaving')
const leavingValue = shallowRef<string | null>(null)
let lastNumeric = props.numeric ?? null
let numberAnimation: ReturnType<NonNullable<typeof number.value>['animate']> | undefined
let leavingAnimation: ReturnType<NonNullable<typeof leaving.value>['animate']> | undefined
let leavingTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let leavingToken = 0

function metricDirection(
  previous: string,
  next: string,
  prevNumeric: number | null | undefined,
  nextNumeric: number | null | undefined,
): -1 | 0 | 1 {
  if (
    nextNumeric != null
    && prevNumeric != null
    && Number.isFinite(nextNumeric)
    && Number.isFinite(prevNumeric)
    && nextNumeric !== prevNumeric
  ) {
    return nextNumeric > prevNumeric ? 1 : -1
  }
  const nextText = next.trim()
  const prevText = previous.trim()
  if (/^\d+$/.test(nextText) && /^\d+$/.test(prevText)) {
    const diff = BigInt(nextText) - BigInt(prevText)
    return diff > 0n ? 1 : diff < 0n ? -1 : 0
  }
  const nextParsed = Number(nextText)
  const prevParsed = Number(prevText)
  if (Number.isFinite(nextParsed) && Number.isFinite(prevParsed) && nextParsed !== prevParsed) {
    return nextParsed > prevParsed ? 1 : -1
  }
  return 0
}

function cancelMotion(): void {
  leavingToken++
  if (leavingTimer !== undefined) {
    globalThis.clearTimeout(leavingTimer)
    leavingTimer = undefined
  }
  numberAnimation?.cancel()
  numberAnimation = undefined
  leavingAnimation?.cancel()
  leavingAnimation = undefined
  leavingValue.value = null
}

// Keep one live accessible node while rolling discrete/rate changes up or down.
watch([() => props.value, reducedMotion], ([value, reduced], [previous]) => {
  const prevNumeric = lastNumeric
  lastNumeric = props.numeric ?? null
  cancelMotion()
  if (reduced || value == null || previous == null || value === previous || globalThis.document.hidden) return
  const direction = metricDirection(previous, value, prevNumeric, props.numeric)
  const offset = direction >= 0 ? 68 : -68
  numberAnimation = number.value?.animate?.(
    direction === 0
      ? [{ opacity: 0.55, transform: 'translateY(2px)' }, { opacity: 1, transform: 'translateY(0)' }]
      : [{ opacity: 0.25, transform: `translateY(${offset}%)` }, { opacity: 1, transform: 'translateY(0)' }],
    { duration: 240, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' },
  )
  if (direction !== 0) {
    leavingValue.value = previous
    const token = ++leavingToken
    leavingTimer = globalThis.setTimeout(() => {
      if (leavingToken === token) leavingValue.value = null
    }, 250)
    void nextTick(() => {
      if (leavingToken !== token || reducedMotion.value || globalThis.document.hidden) return
      leavingAnimation = leaving.value?.animate?.(
        [{ opacity: 1, transform: 'translateY(0)' }, { opacity: 0, transform: `translateY(${-offset}%)` }],
        { duration: 220, easing: 'cubic-bezier(0.22, 1, 0.36, 1)', fill: 'forwards' },
      )
      if (leavingAnimation) {
        leavingAnimation.onfinish = () => {
          if (leavingToken === token) leavingValue.value = null
        }
      }
    })
  }
}, { flush: 'post' })

onScopeDispose(cancelMotion)
</script>

<template>
  <span class="member-metric-value" :class="{ 'member-metric-value--unknown': value == null }">
    <span class="member-metric-value__viewport">
      <span ref="number" class="member-metric-value__number">{{ value ?? t('common.notAvailable') }}</span>
      <span v-if="leavingValue !== null" ref="leaving" class="member-metric-value__leaving" aria-hidden="true">{{ leavingValue }}</span>
    </span>
    <span v-if="value != null && unit" class="member-metric-value__unit">{{ unit }}</span>
  </span>
</template>

<style scoped>
.member-metric-value { display: inline-flex; flex-wrap: wrap; align-items: baseline; gap: .15rem .35rem; max-width: 100%; font-variant-numeric: tabular-nums; }
.member-metric-value__viewport { position: relative; display: inline-flex; align-items: baseline; max-width: 100%; min-width: 0; overflow: hidden; padding-block: .08em; margin-block: -.08em; }
.member-metric-value__number { display: inline-block; min-width: 0; overflow-wrap: anywhere; }
.member-metric-value__leaving { position: absolute; left: 0; top: .08em; pointer-events: none; user-select: none; white-space: nowrap; }
.member-metric-value__unit { color: var(--text-muted); font-size: .72rem; font-weight: 400; }
.member-metric-value--unknown { color: var(--text-muted); font-size: .8rem; font-weight: 400; }
</style>
