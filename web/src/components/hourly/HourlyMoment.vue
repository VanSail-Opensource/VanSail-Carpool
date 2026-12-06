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
const released = computed(() => props.tone === 'released')
let life: number | undefined
let exit: number | undefined

// One short-lived, non-blocking acknowledgement. Reduced motion keeps the
// settled receipt static for a shorter beat instead of particles or drifts.
onMounted(() => {
  notifyHaptic(released.value ? 'warning' : 'success')
  const duration = released.value ? (reducedMotion.value ? 1_800 : 3_000) : (reducedMotion.value ? 1_500 : 2_600)
  life = globalThis.window.setTimeout(() => {
    leaving.value = true
    exit = globalThis.window.setTimeout(() => emit('done'), reducedMotion.value ? 0 : 220)
  }, duration)
})
onScopeDispose(() => {
  globalThis.window.clearTimeout(life)
  globalThis.window.clearTimeout(exit)
})
</script>

<template>
  <div
    class="hourly-moment"
    :class="[`hourly-moment--${tone}`, { 'hourly-moment--leaving': leaving }]"
    data-hourly-moment
    :data-tone="tone"
    role="status"
    aria-live="polite"
  >
    <div class="hourly-moment__panel">
      <div class="hourly-moment__halo" aria-hidden="true" />
      <div v-if="!released" class="hourly-moment__burst" aria-hidden="true">
        <span v-for="index in 8" :key="index" :style="{ '--index': index }" />
      </div>
      <div v-else class="hourly-moment__fall" aria-hidden="true"><i /></div>
      <span class="hourly-moment__seal"><UIcon :name="released ? 'i-ph-power' : 'i-ph-check-bold'" aria-hidden="true" /></span>
      <div class="hourly-moment__copy">
        <strong>{{ t(released ? 'hourly.releasedTitle' : 'hourly.acquiredTitle') }}</strong>
        <span v-if="released">{{ t('hourly.releasedBody', { name }) }}</span>
        <span v-else>{{ props.name }} · {{ t('hourly.acquiredBody', { hours: props.hours ?? 0, price: props.price ?? '' }) }}</span>
        <small>
          <UIcon :name="released ? 'i-ph-clock-countdown' : 'i-ph-infinity'" aria-hidden="true" />
          {{ t(released ? 'hourly.releasedNote' : 'hourly.acquiredNote') }}
        </small>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hourly-moment { position: fixed; z-index: 70; top: max(0.75rem, env(safe-area-inset-top)); inset-inline: 0; display: flex; justify-content: center; padding-inline: 1rem; pointer-events: none; }
.hourly-moment::before { content: ''; position: fixed; inset: 0 0 auto; height: 10rem; background: linear-gradient(to bottom, color-mix(in srgb, var(--canvas) 78%, transparent), transparent); pointer-events: none; }
.hourly-moment__panel { position: relative; z-index: 1; isolation: isolate; display: flex; align-items: center; gap: 0.7rem; width: fit-content; max-width: min(100%, 26rem); padding: 0.72rem 1rem 0.72rem 0.78rem; border: 1px solid color-mix(in srgb, var(--accent) 46%, var(--line)); border-radius: calc(var(--radius-control) + 0.2rem); background: color-mix(in srgb, var(--surface-raised) 97%, var(--canvas)); box-shadow: 0 1rem 3rem color-mix(in srgb, #000 42%, transparent), 0 0 0 0.3rem color-mix(in srgb, var(--accent) 9%, transparent); backdrop-filter: blur(14px); animation: hourly-moment-in 420ms cubic-bezier(.2, .8, .2, 1) both; overflow: hidden; }
.hourly-moment--leaving .hourly-moment__panel { animation: hourly-moment-out 220ms ease-in both; }
.hourly-moment__halo { position: absolute; inset: -60% -20%; z-index: -1; background: radial-gradient(50% 60% at 22% 50%, color-mix(in srgb, var(--accent) 30%, transparent), transparent 70%); animation: hourly-moment-halo 1.8s ease-out both; }
.hourly-moment__burst { position: absolute; left: 1.55rem; top: 50%; width: 0.3rem; height: 0.3rem; }
.hourly-moment__burst span { position: absolute; left: 50%; top: 50%; width: 0.3rem; height: 0.3rem; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0.45rem color-mix(in srgb, var(--accent) 55%, transparent); opacity: 0; animation: hourly-moment-particle 900ms ease-out both; animation-delay: calc(var(--index) * 22ms); }
.hourly-moment__burst span:nth-child(3n) { background: var(--warning); box-shadow: 0 0 0.45rem color-mix(in srgb, var(--warning) 55%, transparent); }
.hourly-moment__seal { display: grid; place-items: center; flex: none; width: 2.2rem; height: 2.2rem; border-radius: 50%; color: #07130c; background: var(--accent); box-shadow: 0 0 0 0.3rem color-mix(in srgb, var(--accent) 16%, transparent); font-size: 1.1rem; animation: hourly-moment-seal 520ms cubic-bezier(.2, .9, .2, 1.2) both; }
.hourly-moment__copy { display: grid; gap: 0.14rem; min-width: 0; }
.hourly-moment__copy strong { color: var(--text-strong); font-size: 0.9rem; font-weight: 650; }
.hourly-moment__copy > span { color: var(--text); font-size: 0.78rem; overflow-wrap: anywhere; }
.hourly-moment__copy small { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-faint); font-size: 0.7rem; }
.hourly-moment__copy small .iconify { color: var(--accent); font-size: 0.8rem; }

/* The release keeps the same receipt shape but drains its color and gravity. */
.hourly-moment--released .hourly-moment__panel { border-color: color-mix(in srgb, var(--text-faint) 42%, var(--line)); background: color-mix(in srgb, var(--surface-raised) 96%, var(--canvas)); box-shadow: 0 1rem 3rem color-mix(in srgb, #000 38%, transparent); animation: hourly-moment-released-in 600ms cubic-bezier(.2, .8, .3, 1) both; }
.hourly-moment--released .hourly-moment__halo { background: radial-gradient(52% 62% at 22% 50%, color-mix(in srgb, #7d8a96 22%, transparent), transparent 72%); animation: none; }
.hourly-moment--released .hourly-moment__seal { color: var(--text-muted); background: color-mix(in srgb, var(--text-faint) 20%, var(--surface)); box-shadow: 0 0 0 0.3rem color-mix(in srgb, var(--text-faint) 8%, transparent); animation: hourly-moment-seal-released 700ms ease-out both; }
.hourly-moment--released .hourly-moment__copy strong { color: var(--text); }
.hourly-moment--released .hourly-moment__copy > span { color: var(--text-muted); }
.hourly-moment--released .hourly-moment__copy small .iconify { color: var(--text-faint); }
.hourly-moment__fall { position: absolute; left: 1.55rem; top: 50%; width: 0.28rem; height: 0.28rem; }
.hourly-moment__fall i { position: absolute; left: 0; top: 0; width: 100%; height: 100%; border-radius: 50%; background: color-mix(in srgb, var(--text-faint) 78%, transparent); animation: hourly-moment-fall 1.9s cubic-bezier(.4, .1, .8, .4) both; }
.hourly-moment--released.hourly-moment--leaving .hourly-moment__panel { animation: hourly-moment-out 260ms ease-in both; }

@keyframes hourly-moment-in { from { opacity: 0; transform: translateY(-10px) scale(0.95); } to { opacity: 1; transform: translateY(0) scale(1); } }
@keyframes hourly-moment-out { to { opacity: 0; transform: translateY(-6px) scale(0.975); } }
@keyframes hourly-moment-halo { from { opacity: 0; transform: scale(0.85); } 22% { opacity: 1; } to { opacity: 0; transform: scale(1.2); } }
@keyframes hourly-moment-seal { from { opacity: 0; transform: scale(0.4) rotate(-16deg); } to { opacity: 1; transform: scale(1) rotate(0); } }
@keyframes hourly-moment-particle { 0% { opacity: 0; transform: rotate(calc(var(--index) * 45deg)) translateY(-0.7rem) scale(0.2); } 22% { opacity: 1; } 100% { opacity: 0; transform: rotate(calc(var(--index) * 45deg)) translateY(-2.7rem) scale(1); } }
@keyframes hourly-moment-released-in { from { opacity: 0; transform: translateY(-5px) scale(0.985); } to { opacity: 1; transform: translateY(0) scale(1); } }
@keyframes hourly-moment-seal-released { from { opacity: 0; transform: scale(0.75) translateY(-2px); } to { opacity: 1; transform: scale(1) translateY(0); } }
@keyframes hourly-moment-fall { 0% { opacity: 0; transform: translateY(-0.35rem) scale(0.6); } 18% { opacity: 1; } 100% { opacity: 0; transform: translateY(2.2rem) scale(0.9); } }
@media (prefers-reduced-motion: reduce) {
  .hourly-moment__panel, .hourly-moment--leaving .hourly-moment__panel, .hourly-moment--released .hourly-moment__panel, .hourly-moment--released.hourly-moment--leaving .hourly-moment__panel, .hourly-moment__seal, .hourly-moment--released .hourly-moment__seal { animation: none; }
  .hourly-moment__halo, .hourly-moment__burst, .hourly-moment__fall { display: none; }
}
</style>
