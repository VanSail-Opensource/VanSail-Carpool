<script setup lang="ts">
import { computed } from 'vue'
import { motion } from 'motion-v'
import type { HourlySquad } from '@/api/hourly'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramProtection } from '@/composables/useTelegramProtection'
import { useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'

export interface HourlyDisableOriginRect {
  left: number
  top: number
  width: number
  height: number
}

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  squad: HourlySquad | null
  originRect?: HourlyDisableOriginRect | null
  title: string
  description: string
  confirmLabel: string
  busy?: boolean
  error?: string | null
}>(), { originRect: null, busy: false, error: null })
const emit = defineEmits<{ confirm: [] }>()

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
useTelegramProtection(computed(() => open.value || Boolean(props.busy)))

const flowInitial = computed(() => {
  if (reducedMotion.value || !props.originRect || typeof globalThis.window === 'undefined') {
    return { opacity: 0.96, x: 0, y: 0, scale: 0.97 }
  }
  const win = globalThis.window
  const dx = Math.max(-440, Math.min(440, props.originRect.left + props.originRect.width / 2 - win.innerWidth / 2))
  const dy = Math.max(-360, Math.min(360, props.originRect.top + props.originRect.height / 2 - win.innerHeight / 2))
  const scale = Math.max(0.76, Math.min(1.06, props.originRect.width / 360))
  return { opacity: 0.72, x: dx, y: dy, scale }
})
</script>

<template>
  <UModal
    v-model:open="open"
    :title="title"
    :description="description"
    :dismissible="!busy"
    :close="false"
    :transition="Boolean(reducedMotion)"
    :ui="{
      overlay: 'hourly-disable-overlay',
      content: reducedMotion
        ? 'overflow-visible tg-glass-modal tg-glass-surface hourly-disable-modal hourly-disable-modal--reduced sm:max-w-md'
        : 'overflow-visible tg-glass-modal tg-glass-surface hourly-disable-modal sm:max-w-md',
      header: 'tg-overlay-header--centered',
      wrapper: 'tg-overlay-copy--centered',
      footer: 'justify-end flex-wrap',
    }"
  >
    <template #body>
      <motion.div
        v-if="squad"
        :key="squad.offer.groupId"
        class="hourly-disable-hero"
        :class="{ 'hourly-disable-hero--reduced': reducedMotion }"
        :initial="flowInitial"
        :animate="{ opacity: 1, x: 0, y: 0, scale: 1 }"
        :transition="reducedMotion ? { duration: 0.08 } : { duration: 0.56, ease: [0.22, 1, 0.36, 1] }"
      >
        <div class="hourly-disable-hero__drizzle" aria-hidden="true"><i /><i /><i /><i /></div>
        <div class="hourly-disable-hero__stage">
          <div class="hourly-cry-face" aria-hidden="true">
            <svg viewBox="0 0 72 72" width="64" height="64" fill="none">
              <circle cx="36" cy="36" r="28" class="hourly-cry-face__ring" />
              <path d="M20 27.5 Q25.5 25 29.5 22.5" class="hourly-cry-face__brow" />
              <path d="M52 27.5 Q46.5 25 42.5 22.5" class="hourly-cry-face__brow" />
              <circle cx="25.5" cy="34" r="3.4" class="hourly-cry-face__eye" />
              <circle cx="46.5" cy="34" r="3.4" class="hourly-cry-face__eye" />
              <circle cx="24.5" cy="32.8" r="1.15" class="hourly-cry-face__glint" />
              <circle cx="45.5" cy="32.8" r="1.15" class="hourly-cry-face__glint" />
              <path d="M27.5 49 Q36 41.5 44.5 49" class="hourly-cry-face__mouth" />
              <path d="M24.2 38 C22.5 42.2 22.5 44.8 24.5 46 C26.5 44.8 26.5 42.2 24.2 38 Z" class="hourly-cry-tear hourly-cry-tear--a" />
              <path d="M47.8 38 C46.1 42.2 46.1 44.8 48.1 46 C50.1 44.8 50.1 42.2 47.8 38 Z" class="hourly-cry-tear hourly-cry-tear--b" />
              <circle cx="22.8" cy="51.5" r="2.1" class="hourly-cry-tear hourly-cry-tear--drop-a" />
              <circle cx="49.2" cy="51.5" r="2.1" class="hourly-cry-tear hourly-cry-tear--drop-b" />
            </svg>
          </div>
          <div class="hourly-disable-hero__copy">
            <strong>{{ squad.squad.name }}</strong>
            <span>{{ formatMemberMoney(squad.offer.hourlyPrice) }}{{ t('hourly.perHour') }}</span>
            <p>{{ t('hourly.disableAsk', { name: squad.squad.name }) }}</p>
          </div>
        </div>
      </motion.div>
      <UAlert v-if="error" color="warning" variant="soft" :title="error" class="mt-3" />
    </template>
    <template #footer="{ close }">
      <UButton color="neutral" variant="outline" :label="t('common.cancel')" :disabled="busy" data-haptic="dismiss" @click="close" />
      <UButton color="error" :label="confirmLabel" :loading="busy" :disabled="busy" data-haptic="destructive" @click="emit('confirm')" />
    </template>
  </UModal>
</template>

<style>
.hourly-disable-overlay { background: radial-gradient(circle at 50% 42%, color-mix(in srgb, #1c2838 72%, transparent), color-mix(in srgb, #05070c 86%, transparent)); backdrop-filter: blur(8px); }
.hourly-disable-modal { overflow: visible; border-color: color-mix(in srgb, #6c87aa 34%, var(--line)); }
.hourly-disable-hero { position: relative; isolation: isolate; overflow: hidden; padding: 0.9rem 1rem; border: 1px solid color-mix(in srgb, #7492b8 30%, var(--line)); border-radius: var(--radius-control); background: radial-gradient(90% 110% at 50% 0%, color-mix(in srgb, #59769c 18%, transparent), color-mix(in srgb, var(--canvas-soft) 92%, #131c2b)); box-shadow: inset 0 1px 0 color-mix(in srgb, #fff 6%, transparent); will-change: transform, opacity; }
.hourly-disable-hero__drizzle { position: absolute; inset: 0; z-index: -1; pointer-events: none; overflow: hidden; opacity: 0.45; }
.hourly-disable-hero__drizzle i { position: absolute; top: -20%; width: 1.5px; height: 22px; border-radius: 999px; background: linear-gradient(to bottom, transparent, color-mix(in srgb, #9ec0e8 65%, transparent)); animation: hourly-drizzle 1.4s linear infinite; }
.hourly-disable-hero__drizzle i:nth-child(1) { left: 14%; animation-delay: 0s; }
.hourly-disable-hero__drizzle i:nth-child(2) { left: 38%; animation-delay: 0.45s; }
.hourly-disable-hero__drizzle i:nth-child(3) { left: 66%; animation-delay: 0.22s; }
.hourly-disable-hero__drizzle i:nth-child(4) { left: 86%; animation-delay: 0.72s; }
.hourly-disable-hero__stage { display: flex; align-items: center; gap: 0.9rem; animation: hourly-cry-slump 3.2s ease-in-out infinite; }
.hourly-cry-face { flex: 0 0 auto; display: grid; place-items: center; filter: drop-shadow(0 8px 16px color-mix(in srgb, #000 30%, transparent)); animation: hourly-cry-sob 2.6s ease-in-out infinite; }
.hourly-cry-face__ring { fill: color-mix(in srgb, #506c8e 18%, var(--surface)); stroke: color-mix(in srgb, #89abd4 48%, var(--line)); stroke-width: 1.8; }
.hourly-cry-face__brow { stroke: color-mix(in srgb, #b8cee6 86%, var(--text-strong)); stroke-width: 2.4; stroke-linecap: round; }
.hourly-cry-face__eye { fill: color-mix(in srgb, #d7e7f8 92%, var(--text-strong)); }
.hourly-cry-face__glint { fill: #ffffff; opacity: 0.9; }
.hourly-cry-face__mouth { stroke: color-mix(in srgb, #b5cbe2 82%, var(--text)); stroke-width: 2.4; stroke-linecap: round; transform-origin: 36px 47px; animation: hourly-cry-quiver 2s ease-in-out infinite; }
.hourly-cry-tear { fill: #7ec2ff; opacity: 0.88; }
.hourly-cry-tear--a { animation: hourly-tear-stream 1.55s ease-in infinite; }
.hourly-cry-tear--b { animation: hourly-tear-stream 1.55s 0.55s ease-in infinite; }
.hourly-cry-tear--drop-a { animation: hourly-tear-drip 1.55s 0.15s ease-in infinite; }
.hourly-cry-tear--drop-b { animation: hourly-tear-drip 1.55s 0.7s ease-in infinite; }
.hourly-disable-hero__copy { display: grid; gap: 0.2rem; min-width: 0; }
.hourly-disable-hero__copy strong { color: var(--text-strong); font-size: 0.98rem; font-weight: 650; overflow-wrap: anywhere; }
.hourly-disable-hero__copy span { color: var(--text-muted); font: 600 0.76rem var(--font-mono); }
.hourly-disable-hero__copy p { margin: 0.18rem 0 0; color: var(--text); font-size: 0.8rem; line-height: 1.45; }
@keyframes hourly-cry-slump { 0%, 100% { transform: translateY(0); } 45% { transform: translateY(2.5px); } }
@keyframes hourly-cry-sob { 0%, 100% { transform: translateY(0) rotate(0deg); } 25% { transform: translateY(1px) rotate(-1.6deg); } 65% { transform: translateY(2px) rotate(1.2deg); } }
@keyframes hourly-cry-quiver { 0%, 100% { transform: scaleY(1); } 50% { transform: scaleY(1.16) scaleX(0.95); } }
@keyframes hourly-tear-stream { 0% { opacity: 0.35; transform: translateY(-1px) scaleY(0.75); } 45% { opacity: 0.95; transform: translateY(5px) scaleY(1.15); } 100% { opacity: 0; transform: translateY(15px) scaleY(0.9); } }
@keyframes hourly-tear-drip { 0% { opacity: 0; transform: translateY(-6px) scale(0.6); } 35% { opacity: 0.85; transform: translateY(2px) scale(1); } 100% { opacity: 0; transform: translateY(14px) scale(0.75); } }
@keyframes hourly-drizzle { 0% { opacity: 0; transform: translateY(0); } 20% { opacity: 0.65; } 100% { opacity: 0; transform: translateY(140px); } }
.hourly-disable-hero--reduced .hourly-disable-hero__drizzle { display: none; }
.hourly-disable-hero--reduced .hourly-disable-hero__stage,
.hourly-disable-hero--reduced .hourly-cry-face,
.hourly-disable-hero--reduced .hourly-cry-face__mouth,
.hourly-disable-hero--reduced .hourly-cry-tear { animation: none; opacity: 0.82; }
@media (prefers-reduced-motion: reduce) {
  .hourly-disable-hero__drizzle { display: none; }
  .hourly-disable-hero__stage, .hourly-cry-face, .hourly-cry-face__mouth, .hourly-cry-tear { animation: none; opacity: 0.82; }
}
</style>
