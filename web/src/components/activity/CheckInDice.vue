<script setup lang="ts">
import { computed } from 'vue'
import type { DiceFace } from './checkInDice'

export type DicePhase = 'idle' | 'rolling' | 'landing' | 'revealed'

const props = withDefaults(defineProps<{
  phase: DicePhase
  face: DiceFace
  reducedMotion?: boolean
  compact?: boolean
  label: string
}>(), {
  reducedMotion: false,
  compact: false,
})

const pipLayouts: Record<DiceFace, readonly number[]> = {
  1: [4],
  2: [0, 8],
  3: [0, 4, 8],
  4: [0, 2, 6, 8],
  5: [0, 2, 4, 6, 8],
  6: [0, 2, 3, 5, 6, 8],
}

const faceRotations: Record<DiceFace, string> = {
  1: ['rotateX(0deg)', 'rotateY(0deg)'].join(' '),
  2: ['rotateX(-90deg)', 'rotateY(0deg)'].join(' '),
  3: ['rotateX(0deg)', 'rotateY(-90deg)'].join(' '),
  4: ['rotateX(0deg)', 'rotateY(90deg)'].join(' '),
  5: ['rotateX(90deg)', 'rotateY(0deg)'].join(' '),
  6: ['rotateX(180deg)', 'rotateY(0deg)'].join(' '),
}

const faces: readonly DiceFace[] = [1, 2, 3, 4, 5, 6]
const cubeStyle = computed(() => ({ '--dice-land': faceRotations[props.face] }))
const isHighRoll = computed(() => props.phase === 'revealed' && props.face >= 5)
const cells = [0, 1, 2, 3, 4, 5, 6, 7, 8] as const
</script>

<template>
  <div
    class="checkin-dice"
    :class="[
      `checkin-dice--${phase}`,
      {
        'checkin-dice--compact': compact,
        'checkin-dice--reduced': reducedMotion,
        'checkin-dice--high': isHighRoll,
      },
    ]"
    role="img"
    :aria-label="label"
  >
    <span class="checkin-dice__halo" aria-hidden="true" />
    <div v-if="reducedMotion" class="checkin-dice__flat" aria-hidden="true">
      <span
        v-for="cell in cells"
        :key="cell"
        class="checkin-dice__pip"
        :class="{ 'checkin-dice__pip--on': pipLayouts[face].includes(cell) }"
      />
    </div>
    <div v-else class="checkin-dice__scene" aria-hidden="true">
      <div class="checkin-dice__cube" :style="cubeStyle">
        <div
          v-for="side in faces"
          :key="side"
          class="checkin-dice__face"
          :class="`checkin-dice__face--${side}`"
        >
          <span
            v-for="cell in cells"
            :key="cell"
            class="checkin-dice__pip"
            :class="{ 'checkin-dice__pip--on': pipLayouts[side].includes(cell) }"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.checkin-dice {
  --dice-size: 4.5rem;
  --dice-half: 2.25rem;
  position: relative;
  display: grid;
  place-items: center;
  width: calc(var(--dice-size) + 2rem);
  height: calc(var(--dice-size) + 1.5rem);
  margin-inline: auto;
}
.checkin-dice--compact {
  --dice-size: 3.1rem;
  --dice-half: 1.55rem;
  width: calc(var(--dice-size) + 1rem);
  height: calc(var(--dice-size) + 0.75rem);
}
.checkin-dice__halo {
  position: absolute;
  inset: -0.25rem;
  border-radius: 999px;
  background: radial-gradient(circle, rgb(139 217 230 / 0.22), transparent 68%);
  opacity: 0;
  pointer-events: none;
  transition: opacity 320ms var(--ease-out);
}
.checkin-dice--high .checkin-dice__halo {
  background: radial-gradient(circle, rgb(232 200 130 / 0.36), rgb(139 217 230 / 0.14) 48%, transparent 72%);
  animation: dice-high-halo 900ms var(--ease-out) both;
}
.checkin-dice__scene {
  width: var(--dice-size);
  height: var(--dice-size);
  perspective: 320px;
}
.checkin-dice__cube {
  position: relative;
  width: 100%;
  height: 100%;
  transform-style: preserve-3d;
  transform: var(--dice-land);
}
.checkin-dice--rolling .checkin-dice__cube {
  will-change: transform;
  animation: dice-tumble 580ms linear infinite;
}
.checkin-dice--landing .checkin-dice__cube {
  will-change: transform;
  animation: dice-land 620ms cubic-bezier(0.2, 0, 0, 1) both;
  animation-timing-function: linear(0, 0.38 14%, 0.85 32%, 1.07 49%, 1.03 65%, 0.99 81%, 1);
}
.checkin-dice__face,
.checkin-dice__flat {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
  place-items: center;
  padding: 0.5rem;
  border-radius: 0.85rem;
  border: 1px solid var(--accent-line);
  background: linear-gradient(155deg, var(--surface-raised), var(--surface));
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.14), 0 8px 20px -10px rgb(0 0 0 / 0.65);
}
.checkin-dice--compact .checkin-dice__face,
.checkin-dice--compact .checkin-dice__flat {
  padding: 0.34rem;
  border-radius: 0.65rem;
}
.checkin-dice__face {
  position: absolute;
  inset: 0;
  backface-visibility: hidden;
}
.checkin-dice__flat {
  width: var(--dice-size);
  height: var(--dice-size);
  transition: opacity 200ms ease-out;
}
.checkin-dice--rolling .checkin-dice__flat { opacity: 0.6; }
.checkin-dice__face--1 { transform: translateZ(var(--dice-half)); }
.checkin-dice__face--2 { transform: rotateX(90deg) translateZ(var(--dice-half)); }
.checkin-dice__face--3 { transform: rotateY(90deg) translateZ(var(--dice-half)); }
.checkin-dice__face--4 { transform: rotateY(-90deg) translateZ(var(--dice-half)); }
.checkin-dice__face--5 { transform: rotateX(-90deg) translateZ(var(--dice-half)); }
.checkin-dice__face--6 { transform: rotateX(180deg) translateZ(var(--dice-half)); }
.checkin-dice__pip {
  width: 0.56rem;
  height: 0.56rem;
  border-radius: 999px;
  opacity: 0;
  background: var(--accent-strong);
  box-shadow: 0 0 8px rgb(139 217 230 / 0.45);
}
.checkin-dice--compact .checkin-dice__pip {
  width: 0.4rem;
  height: 0.4rem;
}
.checkin-dice__pip--on { opacity: 1; }
.checkin-dice--high .checkin-dice__pip--on {
  background: #f4d892;
  box-shadow: 0 0 10px rgb(244 216 146 / 0.55);
}
@keyframes dice-tumble {
  0% { transform: rotateX(0deg) rotateY(0deg) rotateZ(0deg); }
  50% { transform: rotateX(180deg) rotateY(220deg) rotateZ(60deg); }
  100% { transform: rotateX(360deg) rotateY(360deg) rotateZ(0deg); }
}
@keyframes dice-land {
  from { transform: rotateX(-540deg) rotateY(450deg) scale(1.06); }
  to { transform: var(--dice-land) scale(1); }
}
@keyframes dice-high-halo {
  0% { opacity: 0; transform: scale(0.8); }
  40% { opacity: 1; transform: scale(1.06); }
  100% { opacity: 0.65; transform: scale(1); }
}
@media (prefers-reduced-motion: reduce) {
  .checkin-dice--rolling .checkin-dice__cube,
  .checkin-dice--landing .checkin-dice__cube { animation: none; }
  .checkin-dice--high .checkin-dice__halo { animation: none; opacity: 0.55; }
}
</style>
