<script setup lang="ts">
import { Motion } from 'motion-v'
import {
  FINGERPRINT_OS_SPECS,
  type FingerprintOS,
} from './fingerprintProfiles'
import { useI18n } from '@/i18n'

defineProps<{
  modelValue: FingerprintOS
  staticMssV4: number
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: FingerprintOS]
}>()

const { t } = useI18n()
</script>

<template>
  <div class="fp-os-section" :data-disabled="disabled ? 'true' : 'false'" role="radiogroup" :aria-label="t('advanced.fingerprint.osGroup')">
    <h2 class="fp-section-label">{{ t('advanced.fingerprint.osGroup') }}</h2>
    <UButton
      color="neutral"
      variant="soft"
      class="fp-card fp-card--row"
      :ui="{ base: 'w-full justify-between items-center text-start whitespace-normal h-auto px-4 py-3 rounded-2xl' }"
      :data-selected="modelValue === 'off'"
      :aria-checked="modelValue === 'off'"
      :disabled="disabled"
      role="radio"
      @click="emit('update:modelValue', 'off')"
    >
      <Motion v-if="modelValue === 'off'" as="span" layout-id="fp-os-ring" class="fp-active-ring" :transition="{ type: 'spring', duration: 0.34, bounce: 0 }" aria-hidden="true" />
      <div class="fp-row-left">
        <span class="fp-icon"><UIcon name="i-ph-minus-circle" aria-hidden="true" /></span>
        <div class="fp-row-copy">
          <strong>{{ t('advanced.fingerprint.profiles.off.title') }}</strong>
          <span class="fp-desc">{{ t('advanced.fingerprint.profiles.off.desc') }}</span>
        </div>
      </div>
      <UIcon v-if="modelValue === 'off'" name="i-ph-check-circle-fill" class="size-5 shrink-0 text-emerald-400" aria-hidden="true" />
    </UButton>
    <UButton
      color="neutral"
      variant="soft"
      class="fp-card fp-card--row fp-card--adaptive"
      :ui="{ base: 'w-full justify-between items-center text-start whitespace-normal h-auto px-4 py-3.5 rounded-2xl' }"
      :data-selected="modelValue === 'adaptive'"
      :aria-checked="modelValue === 'adaptive'"
      :disabled="disabled"
      role="radio"
      @click="emit('update:modelValue', 'adaptive')"
    >
      <Motion v-if="modelValue === 'adaptive'" as="span" layout-id="fp-os-ring" class="fp-active-ring" :transition="{ type: 'spring', duration: 0.34, bounce: 0 }" aria-hidden="true" />
      <div class="fp-row-left">
        <span class="fp-icon fp-icon--adaptive"><UIcon name="i-ph-waveform" aria-hidden="true" /></span>
        <div class="fp-row-copy">
          <div class="fp-title-row">
            <strong>{{ t('advanced.fingerprint.profiles.adaptive.title') }}</strong>
            <UBadge color="success" variant="subtle" size="xs">{{ t('advanced.fingerprint.recommended') }}</UBadge>
          </div>
          <span class="fp-desc">{{ t('advanced.fingerprint.profiles.adaptive.desc') }}</span>
        </div>
      </div>
      <UIcon v-if="modelValue === 'adaptive'" name="i-ph-check-circle-fill" class="size-5 shrink-0 text-emerald-400" aria-hidden="true" />
    </UButton>
    <div class="fp-grid">
      <UButton
        v-for="(spec, idx) in FINGERPRINT_OS_SPECS"
        :key="spec.id"
        color="neutral"
        variant="soft"
        class="fp-card"
        :ui="{ base: 'flex-col items-start justify-start text-start whitespace-normal h-auto p-3.5 rounded-2xl' }"
        :data-selected="modelValue === spec.id"
        :aria-checked="modelValue === spec.id"
        :disabled="disabled"
        :style="{ '--stagger': `${idx * 45}ms` }" role="radio"
        @click="emit('update:modelValue', spec.id)"
      >
        <Motion v-if="modelValue === spec.id" as="span" layout-id="fp-os-ring" class="fp-active-ring" :transition="{ type: 'spring', duration: 0.34, bounce: 0 }" aria-hidden="true" />
        <div class="fp-card-top">
          <span class="fp-icon"><UIcon :name="spec.icon" aria-hidden="true" /></span>
          <UIcon v-if="modelValue === spec.id" name="i-ph-check-circle-fill" class="size-5 shrink-0 text-emerald-400" aria-hidden="true" />
        </div>
        <strong>{{ t(`advanced.fingerprint.profiles.${spec.id}.title`) }}</strong>
        <span class="fp-desc">{{ t(`advanced.fingerprint.profiles.${spec.id}.desc`) }}</span>
        <code class="fp-spec">TTL {{ spec.ttl }} · MSS {{ staticMssV4 }} · W{{ spec.wscale }}</code>
      </UButton>
    </div>
  </div>
</template>

<style scoped>
.fp-os-section { display: grid; gap: .55rem; transition: opacity 180ms var(--ease-out); }
.fp-os-section[data-disabled='true'] { opacity: 0.52; }
.fp-section-label { margin: 0; font-size: .78rem; font-weight: 600; color: var(--text-muted); letter-spacing: 0.01em; }
.fp-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: .6rem; }
.fp-card { position: relative; overflow: hidden; min-width: 0; display: flex; flex-direction: column; align-items: flex-start; gap: .34rem; border: 1px solid var(--line); background: var(--surface-raised); color: var(--text); cursor: pointer; -webkit-tap-highlight-color: transparent; transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out), transform 150ms var(--ease-out); }
.fp-card--row { flex-direction: row; align-items: center; }
.fp-card--adaptive { background: linear-gradient(155deg, color-mix(in srgb, var(--accent) 8%, var(--surface-raised)), var(--surface-raised) 65%); }
.fp-card[data-selected='true'] { border-color: transparent; }
.fp-row-left { position: relative; z-index: 1; display: flex; align-items: center; gap: .75rem; min-width: 0; flex: 1; }
.fp-row-copy { display: grid; gap: .16rem; min-width: 0; }
.fp-title-row { display: flex; flex-wrap: wrap; align-items: center; gap: .45rem; }
.fp-card-top { position: relative; z-index: 1; display: flex; align-items: center; justify-content: space-between; gap: .5rem; width: 100%; }
.fp-active-ring { position: absolute; inset: 0; border-radius: 16px; border: 1.5px solid color-mix(in srgb, var(--success, #90d4b2) 68%, transparent); background: color-mix(in srgb, var(--success, #90d4b2) 10%, transparent); pointer-events: none; }
@media (hover: hover) { .fp-card:hover:not([data-selected='true']) { border-color: var(--line-strong); background: var(--surface-hover); transform: translateY(-1px); } }
.fp-card:active { transform: scale(var(--press-scale, 0.97)); }
.fp-card:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.fp-icon { position: relative; z-index: 1; display: grid; place-items: center; flex-shrink: 0; width: 2.25rem; height: 2.25rem; border-radius: 10px; font-size: 1.15rem; color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, var(--surface)); transition: color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.fp-icon--adaptive { color: var(--success, #90d4b2); background: color-mix(in srgb, var(--success, #90d4b2) 14%, var(--surface)); }
.fp-card[data-selected='true'] .fp-icon { color: var(--success, #90d4b2); background: color-mix(in srgb, var(--success, #90d4b2) 18%, var(--surface)); }
.fp-card strong { position: relative; z-index: 1; font-size: .92rem; color: var(--text-strong); line-height: 1.25; }
.fp-desc { position: relative; z-index: 1; font-size: .76rem; color: var(--text-muted); line-height: 1.4; flex: 1; }
.fp-spec { position: relative; z-index: 1; font-family: var(--font-mono); font-size: .68rem; color: var(--text-faint); background: color-mix(in srgb, var(--canvas) 62%, transparent); padding: .2rem .48rem; border-radius: 6px; border: 1px solid var(--line); font-variant-numeric: tabular-nums; }
@media (max-width: 640px) { .fp-grid { grid-template-columns: minmax(0, 1fr); } }
@media (prefers-reduced-motion: no-preference) { .fp-card { animation: fp-card-in 240ms cubic-bezier(0.2, 0, 0, 1) var(--stagger, 0ms) both; } }
@keyframes fp-card-in { from { opacity: 0; transform: translate3d(0, 8px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
</style>
