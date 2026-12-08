<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'
import { notifyHaptic } from '@/utils/telegram'

const props = defineProps<{ tone: 'acquired' | 'released'; name: string; hours?: number; price?: string }>()
const emit = defineEmits<{ done: [] }>()
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const leaving = shallowRef(false)
const paused = shallowRef(false)
const released = computed(() => props.tone === 'released')
const totalDuration = computed(() => released.value
  ? (reducedMotion.value ? 1_800 : 3_400)
  : (reducedMotion.value ? 1_800 : 3_600))
const sparks = [
  { x: '-26px', y: '-18px', d: '70ms' },
  { x: '28px', y: '-16px', d: '100ms' },
  { x: '-32px', y: '8px', d: '130ms' },
  { x: '34px', y: '10px', d: '150ms' },
  { x: '-14px', y: '-26px', d: '110ms' },
  { x: '16px', y: '-24px', d: '140ms' },
] as const
let life: number | undefined
let exit: number | undefined
let remaining = 0
let startedAt = 0

function dismiss(): void {
  globalThis.window.clearTimeout(life)
  globalThis.window.clearTimeout(exit)
  if (reducedMotion.value) {
    emit('done')
    return
  }
  leaving.value = true
  exit = globalThis.window.setTimeout(() => emit('done'), 160)
}

function scheduleDismiss(ms: number): void {
  globalThis.window.clearTimeout(life)
  remaining = Math.max(250, ms)
  startedAt = Date.now()
  life = globalThis.window.setTimeout(dismiss, remaining)
}

function pauseTimer(): void {
  if (leaving.value || paused.value) return
  paused.value = true
  globalThis.window.clearTimeout(life)
  remaining = Math.max(250, remaining - (Date.now() - startedAt))
}

function resumeTimer(): void {
  if (leaving.value || !paused.value) return
  paused.value = false
  scheduleDismiss(remaining)
}

function onPointerEnter(event: globalThis.PointerEvent): void {
  if (event.pointerType === 'touch') return
  pauseTimer()
}

function onPointerLeave(event: globalThis.PointerEvent): void {
  if (event.pointerType === 'touch') return
  resumeTimer()
}

onMounted(() => {
  notifyHaptic(released.value ? 'warning' : 'success')
  scheduleDismiss(totalDuration.value)
})
onScopeDispose(() => {
  globalThis.window.clearTimeout(life)
  globalThis.window.clearTimeout(exit)
})
</script>

<template>
  <Teleport to="body">
    <div
      class="hourly-moment"
      :class="[`hourly-moment--${tone}`, { 'hourly-moment--leaving': leaving, 'hourly-moment--paused': paused }]"
      :style="{ '--moment-duration': `${totalDuration}ms` }"
      data-hourly-moment
      :data-tone="tone"
      role="status"
      aria-live="polite"
    >
      <div
        class="hourly-moment__panel"
        @pointerenter="onPointerEnter"
        @pointerleave="onPointerLeave"
        @focusin="pauseTimer"
        @focusout="resumeTimer"
      >
        <span v-if="!released && !reducedMotion" class="hourly-moment__sheen" aria-hidden="true" />
        <span class="hourly-moment__seal" aria-hidden="true">
          <span v-if="!reducedMotion" class="hourly-moment__ring" />
          <template v-if="!released && !reducedMotion">
            <span
              v-for="(spark, idx) in sparks"
              :key="idx"
              class="hourly-moment__spark"
              :style="{ '--sx': spark.x, '--sy': spark.y, '--sd': spark.d }"
            />
          </template>
          <UIcon :name="released ? 'i-ph-power' : 'i-ph-lightning-fill'" />
        </span>
        <div class="hourly-moment__copy">
          <strong>{{ t(released ? 'hourly.releasedTitle' : 'hourly.acquiredTitle') }}</strong>
          <span v-if="released">{{ t('hourly.releasedBody', { name }) }}</span>
          <span v-else><bdi>{{ props.name }}</bdi> · {{ t('hourly.acquiredBody', { hours: props.hours ?? 0, price: props.price ?? '' }) }}</span>
          <small>
            <UIcon :name="released ? 'i-ph-clock-countdown' : 'i-ph-infinity'" aria-hidden="true" />
            {{ t(released ? 'hourly.releasedNote' : 'hourly.acquiredNote') }}
          </small>
        </div>
        <UButton
          color="neutral"
          variant="ghost"
          size="xs"
          icon="i-ph-x-bold"
          class="hourly-moment__close"
          :aria-label="t('common.close')"
          data-haptic="dismiss"
          @click="dismiss"
        />
        <span v-if="!reducedMotion" class="hourly-moment__progress" aria-hidden="true" />
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.hourly-moment { position: fixed; z-index: 9500; top: calc(var(--shell-safe-top, var(--app-safe-top, 0px)) + 0.65rem); inset-inline: 0; display: flex; justify-content: center; padding-inline: max(0.85rem, var(--app-safe-inline, 0px)); pointer-events: none; }
.hourly-moment__panel { pointer-events: auto; position: relative; overflow: hidden; display: flex; align-items: center; gap: 0.78rem; width: fit-content; max-width: min(100%, 28.5rem); padding: 0.78rem 0.72rem 0.86rem 0.9rem; border: 1px solid color-mix(in srgb, var(--accent) 56%, var(--line)); border-radius: var(--radius-panel); background: radial-gradient(95% 110% at 8% 0%, color-mix(in srgb, var(--accent) 18%, transparent), transparent 64%), color-mix(in srgb, var(--surface-raised) 96%, var(--canvas)); box-shadow: 0 20px 44px -10px rgb(0 0 0 / 0.72), 0 0 28px -8px color-mix(in srgb, var(--accent) 34%, transparent), inset 0 1px 0 rgb(255 255 255 / 0.14); -webkit-backdrop-filter: blur(16px); backdrop-filter: blur(16px); }
.hourly-moment--leaving .hourly-moment__panel { animation: hourly-moment-out 150ms ease-out both; }
.hourly-moment__sheen { position: absolute; inset-block: 0; inset-inline-start: -45%; width: 40%; pointer-events: none; background: linear-gradient(108deg, transparent 0%, color-mix(in srgb, var(--accent-strong) 34%, transparent) 50%, transparent 100%); transform: skewX(-20deg); }
.hourly-moment__seal { position: relative; display: grid; place-items: center; flex: none; width: 2.35rem; height: 2.35rem; border-radius: 50%; color: var(--accent-ink); background: linear-gradient(145deg, var(--accent-strong), var(--accent)); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent); font-size: 1.08rem; }
.hourly-moment__ring { position: absolute; inset: -3px; border-radius: inherit; border: 2px solid var(--accent); pointer-events: none; opacity: 0; }
.hourly-moment__spark { position: absolute; width: 4px; height: 4px; border-radius: 50%; background: var(--accent-strong); pointer-events: none; opacity: 0; }
.hourly-moment__copy { position: relative; z-index: 1; display: grid; gap: 0.14rem; min-width: 0; }
.hourly-moment__copy strong { color: var(--text-strong); font-size: 0.92rem; font-weight: 650; letter-spacing: -0.01em; }
.hourly-moment__copy > span { color: var(--text); font-size: 0.8rem; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.hourly-moment__copy small { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-muted); font-size: 0.75rem; }
.hourly-moment__copy small :deep(.iconify) { color: var(--accent); font-size: 0.86rem; }
.hourly-moment__close { position: relative; z-index: 1; flex: none; min-width: 2.25rem; min-height: 2.25rem; color: var(--text-muted); transition: transform var(--press-duration, 150ms) ease-out, color 140ms ease-out; }
.hourly-moment__close:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.hourly-moment__progress { position: absolute; inset-inline: 0; bottom: 0; height: 2.5px; background: linear-gradient(90deg, var(--accent), var(--accent-strong)); transform-origin: left; animation: hourly-moment-drain var(--moment-duration, 3600ms) linear forwards; }
.hourly-moment--paused .hourly-moment__progress { animation-play-state: paused; }
.hourly-moment--released .hourly-moment__panel { border-color: color-mix(in srgb, var(--warning) 44%, var(--line)); background: radial-gradient(90% 105% at 8% 0%, color-mix(in srgb, var(--warning) 14%, transparent), transparent 62%), color-mix(in srgb, var(--surface-raised) 96%, var(--canvas)); box-shadow: 0 18px 40px -10px rgb(0 0 0 / 0.68), inset 0 1px 0 rgb(255 255 255 / 0.08); }
.hourly-moment--released .hourly-moment__seal { color: var(--warning); background: color-mix(in srgb, var(--warning-soft) 85%, var(--surface-hover)); box-shadow: 0 0 0 3px color-mix(in srgb, var(--warning) 18%, transparent); }
.hourly-moment--released .hourly-moment__ring { border-color: var(--warning); }
.hourly-moment--released .hourly-moment__copy small :deep(.iconify) { color: var(--warning); }
.hourly-moment--released .hourly-moment__progress { background: var(--warning); }
@media (min-width: 900px) { .hourly-moment { padding-inline-start: 14.5rem; } }
@media (prefers-reduced-motion: no-preference) {
  .hourly-moment--acquired .hourly-moment__panel { animation: hourly-moment-drop 420ms cubic-bezier(0.16, 1, 0.3, 1) both; }
  .hourly-moment--released .hourly-moment__panel { animation: hourly-moment-calm 300ms cubic-bezier(0.2, 0, 0, 1) both; }
  .hourly-moment--acquired .hourly-moment__sheen { animation: hourly-moment-sheen 720ms 140ms cubic-bezier(0.16, 1, 0.3, 1) both; }
  .hourly-moment--acquired .hourly-moment__seal { animation: hourly-seal-pop 420ms 80ms cubic-bezier(0.16, 1, 0.3, 1) both; }
  .hourly-moment--acquired .hourly-moment__ring { animation: hourly-ring-burst 640ms 120ms cubic-bezier(0.16, 1, 0.3, 1) both; }
  .hourly-moment--released .hourly-moment__ring { animation: hourly-ring-settle 500ms 100ms ease-out both; }
  .hourly-moment__spark { animation: hourly-spark-out 560ms var(--sd, 80ms) cubic-bezier(0.16, 1, 0.3, 1) both; }
}
@keyframes hourly-moment-drop { 0% { opacity: 0; transform: translateY(-22px) scale(0.92); } 65% { opacity: 1; transform: translateY(2px) scale(1.015); } 100% { opacity: 1; transform: none; } }
@keyframes hourly-moment-calm { from { opacity: 0; transform: translateY(-14px) scale(0.96); } to { opacity: 1; transform: none; } }
@keyframes hourly-moment-out { to { opacity: 0; transform: translateY(-10px) scale(0.97); } }
@keyframes hourly-moment-sheen { 0% { opacity: 0; transform: translateX(0) skewX(-20deg); } 25% { opacity: 1; } 100% { opacity: 0; transform: translateX(460%) skewX(-20deg); } }
@keyframes hourly-seal-pop { 0% { transform: scale(0.62); } 65% { transform: scale(1.1); } 100% { transform: scale(1); } }
@keyframes hourly-ring-burst { 0% { opacity: 0.85; transform: scale(0.92); } 100% { opacity: 0; transform: scale(1.68); } }
@keyframes hourly-ring-settle { 0% { opacity: 0.7; transform: scale(1.42); } 100% { opacity: 0; transform: scale(0.96); } }
@keyframes hourly-spark-out { 0% { opacity: 0; transform: translate(0, 0) scale(0.4); } 25% { opacity: 1; } 100% { opacity: 0; transform: translate(var(--sx), var(--sy)) scale(0.2); } }
@keyframes hourly-moment-drain { from { transform: scaleX(1); } to { transform: scaleX(0); } }
@media (prefers-reduced-motion: reduce) {
  .hourly-moment__panel, .hourly-moment--leaving .hourly-moment__panel { animation: none; }
  .hourly-moment__progress, .hourly-moment__sheen, .hourly-moment__ring, .hourly-moment__spark { display: none; }
}
</style>
