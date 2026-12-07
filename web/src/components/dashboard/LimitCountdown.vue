<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, useTemplateRef, watch } from 'vue'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'

const props = defineProps<{ countdown: NonNullable<XNodeUserMetrics['limitCountdown']> }>()
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const kind = computed(() => props.countdown.kind)
const total = computed(() => Math.max(1, props.countdown.totalSeconds))
const seconds = shallowRef(props.countdown.remainingSeconds)
const meter = useTemplateRef<globalThis.HTMLElement>('meter')
let deadline = 0
let frame = 0
let timer: ReturnType<typeof globalThis.setInterval> | undefined
let activeKind = ''
let activeTotal = 0

function left(): number {
  return Math.max(0, (deadline - globalThis.performance.now()) / 1000)
}

function paint(): void {
  const remaining = left()
  const next = Math.ceil(remaining)
  if (next !== seconds.value) seconds.value = next
  if (!meter.value) return
  const progress = Math.min(1, Math.max(0, kind.value === 'release' ? remaining / total.value : 1 - remaining / total.value))
  meter.value.style.transform = `scaleX(${progress})`
}

function schedule(): void {
  stop()
  if (globalThis.document.hidden || left() <= 0) return
  if (reducedMotion.value) {
    timer = globalThis.setInterval(() => {
      paint()
      if (left() <= 0) stop()
    }, 1000)
    return
  }
  frame = globalThis.requestAnimationFrame(tick)
}

function tick(): void {
  frame = 0
  paint()
  if (!reducedMotion.value && left() > 0) frame = globalThis.requestAnimationFrame(tick)
}

function start(): void {
  stop()
  activeKind = props.countdown.kind
  activeTotal = props.countdown.totalSeconds
  deadline = globalThis.performance.now() + props.countdown.remainingSeconds * 1000
  seconds.value = props.countdown.remainingSeconds
  paint()
  schedule()
}

function rebase(next: NonNullable<XNodeUserMetrics['limitCountdown']>): void {
  // Polling repeats the same countdown object. Rebase only when the phase or
  // duration changed, or the server moved by more than one second; otherwise
  // keep the running monotonic clock so the seconds do not blink backwards.
  if (next.kind !== activeKind || next.totalSeconds !== activeTotal || Math.abs(next.remainingSeconds - seconds.value) > 1) {
    start()
  }
}

function stop(): void {
  if (frame) globalThis.cancelAnimationFrame(frame)
  frame = 0
  if (timer) globalThis.clearInterval(timer)
  timer = undefined
}

function visibility(): void {
  if (globalThis.document.hidden) {
    stop()
    return
  }
  paint()
  schedule()
}

watch(reducedMotion, () => {
  paint()
  schedule()
})
watch(() => props.countdown, rebase, { immediate: true })
onMounted(paint)
globalThis.document.addEventListener('visibilitychange', visibility)
onScopeDispose(() => {
  stop()
  globalThis.document.removeEventListener('visibilitychange', visibility)
})

const label = computed(() => t(kind.value === 'release' ? 'memberNodes.countdownRelease' : 'memberNodes.countdownPending'))
const valueText = computed(() => t('memberNodes.countdownSeconds', { seconds: seconds.value }))
</script>

<template>
  <div class="limit-countdown" :data-kind="kind">
    <div class="limit-countdown__row">
      <span class="limit-countdown__label">
        <UIcon :name="kind === 'release' ? 'i-ph-check-circle' : 'i-ph-clock-countdown'" aria-hidden="true" />
        <span>{{ label }}</span>
      </span>
      <span class="limit-countdown__seconds">{{ valueText }}</span>
    </div>
    <div
      class="limit-countdown__meter"
      role="progressbar"
      :aria-label="label"
      :aria-valuemin="0"
      :aria-valuemax="total"
      :aria-valuenow="seconds"
      :aria-valuetext="`${label} ${valueText}`"
    >
      <span ref="meter" />
    </div>
  </div>
</template>

<style scoped>
.limit-countdown { display: grid; gap: .3rem; min-width: 0; }
.limit-countdown__row { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-width: 0; }
.limit-countdown__label { display: inline-flex; align-items: center; gap: .34rem; min-width: 0; color: var(--text-muted); font-size: .73rem; line-height: 1.3; }
.limit-countdown__label :deep(.iconify) { flex: 0 0 auto; color: var(--text-faint); font-size: .88rem; }
.limit-countdown__label > span { min-width: 0; overflow-wrap: anywhere; }
.limit-countdown__seconds { flex: 0 0 auto; color: var(--text); font: 600 .68rem var(--font-mono); font-variant-numeric: tabular-nums; }
.limit-countdown__meter { height: .32rem; overflow: hidden; border-radius: 999px; background: var(--line); }
.limit-countdown__meter > span { display: block; width: 100%; height: 100%; transform-origin: left; border-radius: inherit; background: var(--warning); will-change: transform; }
.limit-countdown[data-kind='block_pending'] .limit-countdown__label,
.limit-countdown[data-kind='block_pending'] .limit-countdown__label :deep(.iconify),
.limit-countdown[data-kind='block_pending'] .limit-countdown__seconds { color: var(--warning); }
.limit-countdown[data-kind='release'] .limit-countdown__meter > span { background: var(--success); }
.limit-countdown[data-kind='release'] .limit-countdown__label,
.limit-countdown[data-kind='release'] .limit-countdown__label :deep(.iconify),
.limit-countdown[data-kind='release'] .limit-countdown__seconds { color: var(--success); }
</style>
