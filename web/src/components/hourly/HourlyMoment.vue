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
  ? (reducedMotion.value ? 1_800 : 3_200)
  : (reducedMotion.value ? 1_600 : 2_800))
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
      @pointerenter="pauseTimer"
      @pointerleave="resumeTimer"
      @focusin="pauseTimer"
      @focusout="resumeTimer"
    >
      <span class="hourly-moment__seal"><UIcon :name="released ? 'i-ph-power' : 'i-ph-check-bold'" aria-hidden="true" /></span>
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
</template>

<style scoped>
.hourly-moment { position: fixed; z-index: 70; top: max(0.75rem, var(--app-safe-top, 0px)); inset-inline: 0; display: flex; justify-content: center; padding-inline: 1rem; pointer-events: none; }
.hourly-moment__panel { pointer-events: auto; position: relative; overflow: hidden; display: flex; align-items: center; gap: 0.72rem; width: fit-content; max-width: min(100%, 27.5rem); padding: 0.76rem 0.78rem 0.82rem 0.88rem; border: 1px solid color-mix(in srgb, var(--accent) 48%, var(--line)); border-radius: var(--radius-panel); background: var(--glass-dialog, var(--surface-raised)); box-shadow: 0 16px 38px rgb(0 0 0 / 0.46); backdrop-filter: blur(12px); animation: hourly-moment-in 280ms cubic-bezier(.2, 0, 0, 1) both; }
.hourly-moment--leaving .hourly-moment__panel { animation: hourly-moment-out 150ms ease-out both; }
.hourly-moment__seal { display: grid; place-items: center; flex: none; width: 2.25rem; height: 2.25rem; border-radius: 50%; color: var(--accent-ink); background: var(--accent); font-size: 1.05rem; }
.hourly-moment__copy { display: grid; gap: 0.14rem; min-width: 0; }
.hourly-moment__copy strong { color: var(--text-strong); font-size: 0.9rem; font-weight: 650; }
.hourly-moment__copy > span { color: var(--text); font-size: 0.8rem; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.hourly-moment__copy small { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-muted); font-size: 0.75rem; }
.hourly-moment__copy small :deep(.iconify) { color: var(--accent); font-size: 0.85rem; }
.hourly-moment__close { position: relative; flex: none; overflow: visible; color: var(--text-muted); transition: transform var(--press-duration, 150ms) ease-out; }
.hourly-moment__close::after { content: ''; position: absolute; inset: -0.5rem; }
.hourly-moment__close:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.hourly-moment__progress { position: absolute; inset-inline: 0; bottom: 0; height: 2px; background: var(--accent); transform-origin: left; animation: hourly-moment-drain var(--moment-duration, 2800ms) linear forwards; }
.hourly-moment--paused .hourly-moment__progress { animation-play-state: paused; }
.hourly-moment--released .hourly-moment__panel { border-color: var(--line-strong); }
.hourly-moment--released .hourly-moment__seal { color: var(--text-muted); background: var(--surface-hover); }
.hourly-moment--released .hourly-moment__copy small :deep(.iconify) { color: var(--text-faint); }
.hourly-moment--released .hourly-moment__progress { background: var(--text-faint); }
@keyframes hourly-moment-in { from { opacity: 0; transform: translateY(-10px) scale(0.97); } to { opacity: 1; transform: none; } }
@keyframes hourly-moment-out { to { opacity: 0; transform: translateY(-8px) scale(0.98); } }
@keyframes hourly-moment-drain { from { transform: scaleX(1); } to { transform: scaleX(0); } }
@media (prefers-reduced-motion: reduce) {
  .hourly-moment__panel, .hourly-moment--leaving .hourly-moment__panel { animation: none; }
  .hourly-moment__progress { display: none; }
}
</style>
