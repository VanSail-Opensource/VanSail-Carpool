<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  scene: 'diy' | 'fingerprint' | 'eim-nat'
  profile?: string
  cellular?: boolean
  active?: boolean
}>()

const baseOs = computed(() => {
  const raw = props.profile ?? 'off'
  if (raw === 'adaptive' || raw === 'adaptive_wifi' || raw === 'adaptive_cellular') return 'adaptive'
  const stripped = raw.replace(/_cellular$/, '')
  if (stripped === 'macos' || stripped === 'ios') return 'apple'
  if (stripped === 'android') return 'linux'
  return stripped
})
const isCellular = computed(() => props.cellular ?? Boolean(props.profile?.endsWith('_cellular')))
const isAdaptive = computed(() => baseOs.value === 'adaptive')

const fpBars = computed(() => {
  const mss = props.profile === 'adaptive' ? 0.84 : isCellular.value ? 0.68 : 0.94
  switch (baseOs.value) {
    case 'win11': return { ttl: 0.88, mss, win: 0.72 }
    case 'apple': return { ttl: 0.48, mss, win: 0.58 }
    case 'linux': return { ttl: 0.48, mss, win: 0.66 }
    case 'adaptive': return { ttl: 0.76, mss, win: 0.82 }
    default: return { ttl: 0.36, mss: 0.6, win: 0.44 }
  }
})
</script>

<template>
  <svg v-if="scene === 'diy'" class="hero-svg" viewBox="0 0 200 112" fill="none" aria-hidden="true">
    <defs>
      <linearGradient id="diy-line" x1="0" y1="56" x2="200" y2="56" gradientUnits="userSpaceOnUse">
        <stop offset="0%" stop-color="currentColor" stop-opacity="0.25" />
        <stop offset="50%" stop-color="currentColor" stop-opacity="0.95" />
        <stop offset="100%" stop-color="#90d4b2" stop-opacity="0.95" />
      </linearGradient>
    </defs>
    <path d="M18 56 H78 C108 56 112 24 148 24 H178" stroke="url(#diy-line)" stroke-width="2" stroke-linecap="round" class="flow-path flow-path--a" />
    <path d="M18 56 H178" stroke="url(#diy-line)" stroke-width="2" stroke-linecap="round" class="flow-path flow-path--b" />
    <path d="M18 56 H78 C108 56 112 88 148 88 H178" stroke="#f0a5b3" stroke-opacity="0.65" stroke-width="1.75" stroke-dasharray="5 6" stroke-linecap="round" class="flow-path flow-path--c" />
    <circle cx="18" cy="56" r="6" fill="currentColor" class="pulse-dot" />
    <polygon points="82,42 98,56 82,70 66,56" fill="color-mix(in srgb, currentColor 22%, #111820)" stroke="currentColor" stroke-width="1.75" class="prism-node" />
    <circle cx="178" cy="24" r="5" fill="#90d4b2" />
    <circle cx="178" cy="56" r="5" fill="currentColor" />
    <rect x="173" y="83" width="10" height="10" rx="2.5" stroke="#f0a5b3" stroke-width="1.75" fill="rgb(240 165 179 / 0.14)" />
    <circle r="3.2" fill="#f6fafd" class="packet-dot packet-dot--1" />
    <circle r="2.8" fill="#90d4b2" class="packet-dot packet-dot--2" />
  </svg>

  <svg v-else-if="scene === 'fingerprint'" class="hero-svg" viewBox="0 0 210 128" fill="none" aria-hidden="true">
    <g stroke="currentColor" stroke-opacity="0.34" stroke-width="1.6" stroke-linecap="round">
      <path d="M26 78 C26 42 52 24 72 24 C92 24 114 42 114 78" />
      <path d="M36 86 C36 48 54 34 72 34 C90 34 104 48 104 86" stroke-opacity="0.62" />
      <path d="M46 92 C46 56 58 44 72 44 C86 44 94 56 94 92" stroke-opacity="0.88" />
      <path d="M56 96 C56 64 63 54 72 54 C81 54 84 64 84 96" stroke="#90d4b2" stroke-opacity="0.95" />
      <path d="M66 96 C66 76 68 66 72 66 C76 66 76 76 76 96" stroke="#f6fafd" stroke-opacity="0.85" />
    </g>
    <rect x="20" y="20" width="102" height="3" rx="1.5" fill="currentColor" class="scan-bar" />
    <g transform="translate(128, 34)">
      <rect x="0" y="0" width="70" height="7" rx="3.5" fill="rgb(255 255 255 / 0.08)" />
      <rect x="0" y="0" width="70" height="7" rx="3.5" fill="currentColor" class="fp-bar" :style="{ transform: `scaleX(${fpBars.ttl})` }" />
      <rect x="0" y="20" width="70" height="7" rx="3.5" fill="rgb(255 255 255 / 0.08)" />
      <rect x="0" y="20" width="70" height="7" rx="3.5" fill="#90d4b2" class="fp-bar" :style="{ transform: `scaleX(${fpBars.mss})` }" />
      <rect x="0" y="40" width="70" height="7" rx="3.5" fill="rgb(255 255 255 / 0.08)" />
      <rect x="0" y="40" width="70" height="7" rx="3.5" fill="currentColor" class="fp-bar" :style="{ transform: `scaleX(${fpBars.win})` }" />
      <rect x="0" y="58" width="24" height="3" rx="1.5" fill="rgb(255 255 255 / 0.16)" />
      <rect x="30" y="58" width="16" height="3" rx="1.5" fill="currentColor" fill-opacity="0.35" />
    </g>
    <g v-if="isCellular && baseOs !== 'off'" class="cell-waves" stroke="#90d4b2" stroke-width="1.6" stroke-linecap="round">
      <path d="M180 86 Q188 92 180 98" class="cell-wave cell-wave--1" />
      <path d="M186 82 Q198 92 186 102" class="cell-wave cell-wave--2" />
      <circle cx="173" cy="92" r="2.2" fill="#90d4b2" stroke="none" />
    </g>
    <g v-else-if="isAdaptive" class="cell-waves" stroke="#90d4b2" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
      <path d="M172 92 H192 M177 87 L172 92 L177 97 M187 87 L192 92 L187 97" class="cell-wave cell-wave--1" />
    </g>
  </svg>

  <svg v-else class="hero-svg" :class="{ 'is-active': active }" viewBox="0 0 210 124" fill="none" aria-hidden="true">
    <path d="M98 62 L182 22" class="cone-ray" :stroke="active ? '#90d4b2' : 'currentColor'" :stroke-opacity="active ? 0.9 : 0.2" stroke-width="2" />
    <path d="M98 62 L182 62" class="cone-ray cone-ray--mid" :stroke="active ? '#90d4b2' : 'currentColor'" :stroke-opacity="active ? 0.95 : 0.55" stroke-width="2.2" />
    <path d="M98 62 L182 102" class="cone-ray" :stroke="active ? '#90d4b2' : 'currentColor'" :stroke-opacity="active ? 0.9 : 0.2" stroke-width="2" />
    <path d="M98 62 L182 22 L182 102 Z" fill="#90d4b2" :fill-opacity="active ? 0.12 : 0" class="cone-fill" />
    <path d="M22 62 H84" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" class="flow-path flow-path--b" />
    <line x1="126" y1="14" x2="126" y2="44" stroke="#f0a5b3" stroke-width="2.5" stroke-linecap="round" class="nat-gate" :style="{ opacity: active ? 0 : 0.72 }" />
    <line x1="126" y1="80" x2="126" y2="110" stroke="#f0a5b3" stroke-width="2.5" stroke-linecap="round" class="nat-gate" :style="{ opacity: active ? 0 : 0.72 }" />
    <rect x="76" y="42" width="32" height="40" rx="9" fill="color-mix(in srgb, currentColor 16%, #111820)" :stroke="active ? '#90d4b2' : 'currentColor'" stroke-width="1.8" class="nat-box" />
    <circle cx="92" cy="62" r="5" :fill="active ? '#90d4b2' : 'currentColor'" class="pulse-dot" />
    <circle cx="20" cy="62" r="5.5" fill="currentColor" />
    <circle cx="182" cy="22" r="5.5" :fill="active ? '#90d4b2' : '#405466'" class="peer-dot" />
    <circle cx="182" cy="62" r="5.5" :fill="active ? '#90d4b2' : 'currentColor'" class="peer-dot" />
    <circle cx="182" cy="102" r="5.5" :fill="active ? '#90d4b2' : '#405466'" class="peer-dot" />
  </svg>
</template>

<style scoped>
.hero-svg { width: 100%; max-width: 210px; height: auto; color: var(--hero-color, var(--accent, #8bd9e6)); overflow: visible; }
.fp-bar { transform-origin: left center; transition: transform 320ms cubic-bezier(0.2, 0, 0, 1); }
.cone-fill, .cone-ray, .nat-gate, .peer-dot, .nat-box { transition: opacity 260ms var(--ease-out), fill-opacity 260ms var(--ease-out), stroke 260ms var(--ease-out), fill 260ms var(--ease-out); }

@media (prefers-reduced-motion: no-preference) {
  .flow-path { stroke-dasharray: 8 7; animation: dash-flow 2.2s linear infinite; }
  .flow-path--c { animation-duration: 3.4s; }
  .is-active .cone-ray { stroke-dasharray: 7 6; animation: dash-flow 1.8s linear infinite; }
  .scan-bar { animation: fp-scan 2.8s ease-in-out infinite alternate; }
  .cell-wave--1 { animation: wave-ping 1.8s ease-in-out infinite; }
  .cell-wave--2 { animation: wave-ping 1.8s ease-in-out infinite 0.35s; }
  .pulse-dot { transform-box: fill-box; transform-origin: center; animation: dot-pulse 2.2s ease-in-out infinite; }
  .prism-node { transform-box: fill-box; transform-origin: center; animation: prism-breathe 3.6s ease-in-out infinite; }
  .packet-dot--1 { offset-path: path("M18 56 H78 C108 56 112 24 148 24 H178"); animation: packet-travel 2.8s linear infinite; }
  .packet-dot--2 { offset-path: path("M18 56 H178"); animation: packet-travel 2.2s linear infinite 0.7s; }
}
@media (prefers-reduced-motion: reduce) {
  .scan-bar { opacity: 0.45; transform: translateY(34px); }
  .packet-dot { display: none; }
}
@keyframes dash-flow { from { stroke-dashoffset: 30; } to { stroke-dashoffset: 0; } }
@keyframes fp-scan { from { transform: translateY(0); opacity: 0.25; } 50% { opacity: 0.95; } to { transform: translateY(72px); opacity: 0.25; } }
@keyframes wave-ping { 0%, 100% { opacity: 0.28; } 50% { opacity: 0.95; } }
@keyframes dot-pulse { 0%, 100% { transform: scale(1); opacity: 0.95; } 50% { transform: scale(1.22); opacity: 0.68; } }
@keyframes prism-breathe { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.06); } }
@keyframes packet-travel { 0% { offset-distance: 0%; opacity: 0; } 12%, 88% { opacity: 1; } 100% { offset-distance: 100%; opacity: 0; } }
</style>
