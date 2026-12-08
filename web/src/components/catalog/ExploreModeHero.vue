<script setup lang="ts">
import { computed } from 'vue'
import { AnimatePresence, motion } from 'motion-v'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'

const props = defineProps<{
  mode: 'payg' | 'combo'
  direction: 1 | -1
  switchSeq: number
}>()

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()

const isHourly = computed(() => props.mode === 'combo')
const headline = computed(() => t(isHourly.value ? 'payg.exploreHero.hourlyTitle' : 'payg.exploreHero.trafficTitle'))
const hint = computed(() => t(isHourly.value ? 'payg.exploreHero.hourlyHint' : 'payg.exploreHero.trafficHint'))
const iconName = computed(() => isHourly.value ? 'i-ph-infinity' : 'i-ph-arrows-down-up-bold')
const swapTransition = computed(() => reducedMotion.value
  ? { duration: 0.1, ease: 'easeOut' as const }
  : { duration: 0.22, ease: [0.2, 0, 0, 1] as const })
</script>

<template>
  <div class="explore-hero" :class="{ 'explore-hero--hourly': isHourly }">
    <span v-if="switchSeq > 0 && !reducedMotion" :key="`sweep-${switchSeq}`" class="explore-hero__sweep" aria-hidden="true" />
    <span class="explore-hero__glow" aria-hidden="true" />
    <div class="explore-hero__stage">
      <AnimatePresence mode="popLayout" :initial="false">
        <motion.div
          :key="mode"
          class="explore-hero__content"
          :initial="reducedMotion ? { opacity: 0 } : { opacity: 0, x: direction * 14, filter: 'blur(3px)' }"
          :animate="{ opacity: 1, x: 0, filter: 'blur(0px)' }"
          :exit="reducedMotion ? { opacity: 0 } : { opacity: 0, x: direction * -14, filter: 'blur(3px)' }"
          :transition="swapTransition"
        >
          <span class="explore-hero__crest" aria-hidden="true">
            <span v-if="switchSeq > 0 && !reducedMotion" :key="`ring-${switchSeq}`" class="explore-hero__ring" />
            <UIcon :name="iconName" />
          </span>
          <div class="explore-hero__copy">
            <strong>{{ headline }}</strong>
            <span>{{ hint }}</span>
          </div>
        </motion.div>
      </AnimatePresence>
    </div>
  </div>
</template>

<style scoped>
.explore-hero {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  min-height: 3.4rem;
  padding: 0.58rem 0.88rem;
  border: 1px solid color-mix(in srgb, var(--accent) 26%, var(--line));
  border-radius: var(--radius-panel);
  background: linear-gradient(125deg, color-mix(in srgb, var(--accent) 10%, var(--surface)) 0%, var(--surface) 62%);
  transition: border-color 220ms ease-out, background-color 220ms ease-out;
}
.explore-hero--hourly {
  border-color: color-mix(in srgb, var(--accent) 44%, var(--line));
  background: linear-gradient(125deg, color-mix(in srgb, var(--accent) 16%, var(--surface-raised)) 0%, var(--surface) 66%);
}
.explore-hero__glow {
  position: absolute;
  inset: -40% auto -40% -10%;
  width: 48%;
  pointer-events: none;
  background: radial-gradient(closest-side, color-mix(in srgb, var(--accent) 18%, transparent), transparent 72%);
  opacity: 0.7;
  transition: transform 340ms cubic-bezier(.2, 0, 0, 1), opacity 220ms ease-out;
}
.explore-hero--hourly .explore-hero__glow {
  transform: translateX(35%);
  opacity: 1;
}
.explore-hero__sweep {
  position: absolute;
  inset-block: 0;
  inset-inline-start: -35%;
  width: 34%;
  pointer-events: none;
  background: linear-gradient(108deg, transparent 0%, color-mix(in srgb, var(--accent-strong) 28%, transparent) 50%, transparent 100%);
  transform: skewX(-20deg);
  animation: explore-hero-sweep 520ms cubic-bezier(.2, 0, 0, 1) both;
}
.explore-hero__stage {
  position: relative;
  z-index: 1;
  width: 100%;
  min-width: 0;
  min-height: 2.1rem;
  display: grid;
  align-items: center;
}
.explore-hero__content {
  display: flex;
  align-items: center;
  gap: 0.72rem;
  min-width: 0;
  width: 100%;
}
.explore-hero__crest {
  position: relative;
  display: grid;
  place-items: center;
  flex: none;
  width: 2.1rem;
  height: 2.1rem;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--line));
  background: color-mix(in srgb, var(--accent-soft) 75%, var(--canvas-soft));
  color: var(--accent-strong);
  font-size: 1.05rem;
}
.explore-hero__ring {
  position: absolute;
  inset: -2px;
  border-radius: inherit;
  border: 1.5px solid var(--accent);
  pointer-events: none;
  animation: explore-hero-ring 480ms cubic-bezier(.16, 1, .3, 1) both;
}
.explore-hero__copy {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.14rem 0.55rem;
  min-width: 0;
}
.explore-hero__copy strong {
  color: var(--text-strong);
  font-size: 0.92rem;
  font-weight: 650;
  letter-spacing: -0.015em;
}
.explore-hero__copy span {
  color: var(--text-muted);
  font-size: 0.78rem;
  line-height: 1.35;
}
@keyframes explore-hero-sweep {
  0% { opacity: 0; transform: translateX(0) skewX(-20deg); }
  25% { opacity: 1; }
  100% { opacity: 0; transform: translateX(460%) skewX(-20deg); }
}
@keyframes explore-hero-ring {
  0% { opacity: 0.75; transform: scale(0.92); }
  100% { opacity: 0; transform: scale(1.45); }
}
@media (prefers-reduced-motion: reduce) {
  .explore-hero__glow { transition: none; }
  .explore-hero__sweep, .explore-hero__ring { display: none; }
}
</style>
