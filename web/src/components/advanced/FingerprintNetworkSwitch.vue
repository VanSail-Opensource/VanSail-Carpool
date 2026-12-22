<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Motion } from 'motion-v'
import type { FingerprintNetwork } from './fingerprintProfiles'
import { useI18n } from '@/i18n'

const props = defineProps<{
  modelValue: FingerprintNetwork
  isAdaptive?: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: FingerprintNetwork]
}>()

const { t } = useI18n()
const trackRef = shallowRef<{ querySelectorAll: (selector: string) => ArrayLike<{ focus: () => void }> } | null>(null)

const modes = computed(() => {
  const staticModes = [
    { id: 'normal' as const, icon: 'i-ph-wifi-high' },
    { id: 'cellular' as const, icon: 'i-ph-cell-signal-high' },
  ]
  if (!props.isAdaptive) return staticModes
  return [{ id: 'passthrough' as const, icon: 'i-ph-arrows-left-right' }, ...staticModes]
})

function onKeydown(event: { key: string; preventDefault: () => void }, index: number): void {
  if (props.disabled) return
  const list = modes.value
  let next = -1
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') next = (index + 1) % list.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') next = (index - 1 + list.length) % list.length
  if (next < 0) return
  event.preventDefault()
  const target = list[next]
  if (target) {
    emit('update:modelValue', target.id)
    trackRef.value?.querySelectorAll('[role="radio"]')[next]?.focus()
  }
}
</script>

<template>
  <section class="fp-net-section" :data-disabled="disabled ? 'true' : 'false'">
    <div class="fp-net-head">
      <h2 class="fp-section-label">{{ t('advanced.fingerprint.networkGroup') }}</h2>
      <span v-if="isAdaptive" class="fp-net-hint">{{ t('advanced.fingerprint.adaptiveMssLabel') }}</span>
    </div>
    <div
      ref="trackRef"
      class="fp-net-track"
      :data-cols="modes.length"
      role="radiogroup"
      :aria-label="t('advanced.fingerprint.networkGroup')"
    >
      <UButton
        v-for="(mode, index) in modes"
        :key="mode.id"
        color="neutral"
        variant="ghost"
        class="fp-net-btn"
        :ui="{ base: 'relative w-full h-auto justify-start items-start text-start whitespace-normal px-3 py-2.5 rounded-[9px]' }"
        :disabled="disabled"
        :data-active="modelValue === mode.id"
        :aria-checked="modelValue === mode.id"
        role="radio"
        @click="emit('update:modelValue', mode.id)"
        @keydown="onKeydown($event, index)"
      >
        <Motion
          v-if="modelValue === mode.id"
          as="span"
          layout-id="fp-network-active-pill"
          class="fp-net-pill"
          :transition="{ type: 'spring', duration: 0.3, bounce: 0 }"
          aria-hidden="true"
        />
        <span class="fp-net-content">
          <UIcon :name="mode.icon" class="size-4 shrink-0 fp-net-icon" aria-hidden="true" />
          <span class="fp-net-text">
            <strong>{{ t(`advanced.fingerprint.network.${mode.id}.title`) }}</strong>
            <small>{{ t(`advanced.fingerprint.network.${mode.id}.desc`) }}</small>
          </span>
        </span>
      </UButton>
    </div>
  </section>
</template>

<style scoped>
.fp-net-section { display: grid; gap: .5rem; transition: opacity 180ms var(--ease-out); }
.fp-net-section[data-disabled='true'] { opacity: 0.48; }
.fp-net-head { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: .5rem; }
.fp-section-label { margin: 0; font-size: .78rem; font-weight: 600; color: var(--text-muted); letter-spacing: 0.01em; }
.fp-net-hint { font-size: .72rem; color: var(--text-faint); }
.fp-net-track {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px;
  padding: 4px;
  border-radius: 14px;
  border: 1px solid var(--line);
  background: color-mix(in srgb, var(--canvas) 55%, var(--surface));
}
.fp-net-track[data-cols='3'] { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.fp-net-btn { position: relative; min-width: 0; height: 100%; border-radius: 9px; overflow: hidden; -webkit-tap-highlight-color: transparent; transition: transform 150ms var(--ease-out), background-color 160ms var(--ease-out); }
@media (hover: hover) {
  .fp-net-btn:hover:not(:disabled):not([data-active='true']) { background: color-mix(in srgb, var(--surface-raised) 55%, transparent); }
}
.fp-net-btn:active:not(:disabled) { transform: scale(0.97); }
.fp-net-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.fp-net-pill {
  position: absolute;
  inset: 0;
  border-radius: 9px;
  border: 1px solid color-mix(in srgb, var(--success, #90d4b2) 55%, var(--line));
  background: color-mix(in srgb, var(--success, #90d4b2) 13%, var(--surface-raised));
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.08);
  pointer-events: none;
}
.fp-net-content { position: relative; z-index: 1; display: flex; align-items: flex-start; gap: .55rem; width: 100%; min-width: 0; }
.fp-net-icon { margin-top: .16rem; color: var(--text-muted); transition: color 180ms var(--ease-out); }
.fp-net-btn[data-active='true'] .fp-net-icon { color: var(--success, #90d4b2); }
.fp-net-text { display: grid; gap: .18rem; min-width: 0; }
.fp-net-text strong { font-size: .82rem; font-weight: 600; color: var(--text-strong); line-height: 1.25; }
.fp-net-text small { font-family: var(--font-mono); font-size: .68rem; color: var(--text-muted); line-height: 1.35; font-variant-numeric: tabular-nums; }
@media (max-width: 680px) {
  .fp-net-track[data-cols='3'] { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 520px) {
  .fp-net-track[data-cols='2'] { grid-template-columns: minmax(0, 1fr); }
}
</style>
