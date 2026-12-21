<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  scene: 'hub' | 'abuse'
  score?: number | null
}>()

const clampedScore = computed(() => Math.max(0, Math.min(1, Number(props.score ?? 0))))
const arcLength = 213.6
const dashOffset = computed(() => arcLength * (1 - clampedScore.value))
const scoreLabel = computed(() => (props.score == null ? '—' : clampedScore.value.toFixed(2)))
</script>

<template>
  <svg v-if="scene === 'hub'" class="shield-svg" viewBox="0 0 180 128" fill="none" aria-hidden="true">
    <circle cx="90" cy="64" r="52" stroke="currentColor" stroke-opacity="0.14" stroke-dasharray="4 6" class="orbit-ring" />
    <circle cx="90" cy="64" r="36" stroke="currentColor" stroke-opacity="0.28" />
    <g class="orbit-sat">
      <circle cx="142" cy="64" r="4" fill="#90d4b2" />
      <circle cx="38" cy="64" r="3.2" fill="currentColor" />
    </g>
    <path d="M90 22 L124 37 V64 C124 85 109 101 90 108 C71 101 56 85 56 64 V37 L90 22 Z" fill="color-mix(in srgb, currentColor 16%, #111820)" stroke="currentColor" stroke-width="2" class="shield-shell" />
    <path d="M90 36 L112 46 V63 C112 77 102 89 90 94 C78 89 68 77 68 63 V46 L90 36 Z" fill="color-mix(in srgb, #90d4b2 14%, transparent)" stroke="#90d4b2" stroke-opacity="0.7" stroke-width="1.25" />
    <path d="M79 63 L87 71 L103 54" stroke="#f6fafd" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" />
    <circle cx="90" cy="64" r="44" stroke="currentColor" stroke-opacity="0.35" stroke-width="1.2" class="ping-ring" />
  </svg>

  <svg v-else class="shield-svg" viewBox="0 0 180 124" fill="none" aria-hidden="true">
    <path d="M22 96 A68 68 0 1 1 158 96" stroke="rgb(255 255 255 / 0.1)" stroke-width="10" stroke-linecap="round" />
    <path
      d="M22 96 A68 68 0 1 1 158 96"
      stroke="currentColor"
      stroke-width="10"
      stroke-linecap="round"
      :stroke-dasharray="arcLength"
      :stroke-dashoffset="dashOffset"
      class="gauge-arc"
    />
    <path d="M44 100 H68 L74 90 L82 110 L90 86 L98 100 H136" stroke="currentColor" stroke-opacity="0.6" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="ekg-line" />
    <circle cx="90" cy="56" r="18" stroke="currentColor" stroke-opacity="0.22" stroke-width="1.2" class="ping-ring" />
    <text x="90" y="56" text-anchor="middle" dominant-baseline="central" fill="var(--text-strong, #f6fafd)" font-size="22" font-weight="700" font-family="var(--font-mono)">{{ scoreLabel }}</text>
  </svg>
</template>

<style scoped>
.shield-svg { width: 100%; max-width: 192px; height: auto; color: var(--hero-color, var(--accent, #8bd9e6)); overflow: visible; }
.gauge-arc { transition: stroke-dashoffset 520ms cubic-bezier(0.2, 0, 0, 1), stroke 260ms var(--ease-out); }

@media (prefers-reduced-motion: no-preference) {
  .orbit-ring { transform-origin: 90px 64px; animation: slow-spin 22s linear infinite; }
  .orbit-sat { transform-origin: 90px 64px; animation: slow-spin 9s linear infinite reverse; }
  .shield-shell { transform-box: fill-box; transform-origin: center; animation: shield-float 4.2s ease-in-out infinite; }
  .ping-ring { transform-origin: 90px 64px; animation: radar-ping 3s ease-out infinite; }
  .ekg-line { stroke-dasharray: 120; animation: ekg-trace 3.2s linear infinite; }
}
@media (prefers-reduced-motion: reduce) {
  .ping-ring { opacity: 0; }
}
@keyframes slow-spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }
@keyframes shield-float { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-3px); } }
@keyframes radar-ping { 0% { transform: scale(0.84); opacity: 0.55; } 100% { transform: scale(1.26); opacity: 0; } }
@keyframes ekg-trace { from { stroke-dashoffset: 120; } to { stroke-dashoffset: -120; } }
</style>
