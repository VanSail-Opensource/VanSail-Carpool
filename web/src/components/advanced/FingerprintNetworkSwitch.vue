<script setup lang="ts">
import { Motion } from 'motion-v'
import { useI18n } from '@/i18n'

defineProps<{
  modelValue: 'normal' | 'cellular'
  disabled?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: 'normal' | 'cellular']
}>()

const { t } = useI18n()
const modes = [
  { id: 'normal', icon: 'i-ph-wifi-high' },
  { id: 'cellular', icon: 'i-ph-cell-signal-high' },
] as const
</script>

<template>
  <section class="fp-net-section" :data-disabled="disabled ? 'true' : 'false'">
    <h2 class="fp-section-label">{{ t('advanced.fingerprint.networkGroup') }}</h2>
    <div
      class="fp-net-track"
      role="radiogroup"
      :aria-label="t('advanced.fingerprint.networkGroup')"
    >
      <UButton
        v-for="mode in modes"
        :key="mode.id"
        color="neutral"
        variant="ghost"
        class="fp-net-btn"
        :ui="{ base: 'relative w-full h-auto justify-start items-start text-start whitespace-normal px-3.5 py-2.5 rounded-[10px]' }"
        :disabled="disabled"
        :data-active="modelValue === mode.id"
        :aria-checked="modelValue === mode.id"
        role="radio"
        @click="emit('update:modelValue', mode.id)"
      >
        <Motion
          v-if="modelValue === mode.id"
          as="span"
          layout-id="fp-network-active-pill"
          class="fp-net-pill"
          :transition="{ type: 'spring', duration: 0.32, bounce: 0 }"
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
.fp-net-section[data-disabled='true'] { opacity: 0.5; }
.fp-section-label { margin: 0; font-size: .78rem; font-weight: 600; color: var(--text-muted); letter-spacing: 0.01em; }
.fp-net-track {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .3rem;
  padding: .3rem;
  border-radius: 14px;
  border: 1px solid var(--line);
  background: color-mix(in srgb, var(--canvas) 55%, var(--surface));
}
.fp-net-btn { position: relative; border-radius: 10px; overflow: hidden; -webkit-tap-highlight-color: transparent; transition: transform 150ms var(--ease-out); }
.fp-net-btn:active:not(:disabled) { transform: scale(0.96); }
.fp-net-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.fp-net-pill {
  position: absolute;
  inset: 0;
  border-radius: 10px;
  border: 1px solid color-mix(in srgb, var(--success, #90d4b2) 55%, var(--line));
  background: color-mix(in srgb, var(--success, #90d4b2) 13%, var(--surface-raised));
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.08);
  pointer-events: none;
}
.fp-net-content { position: relative; z-index: 1; display: flex; align-items: flex-start; gap: .6rem; width: 100%; }
.fp-net-icon { margin-top: .15rem; color: var(--text-muted); transition: color 180ms var(--ease-out); }
.fp-net-btn[data-active='true'] .fp-net-icon { color: var(--success, #90d4b2); }
.fp-net-text { display: grid; gap: .15rem; min-width: 0; }
.fp-net-text strong { font-size: .84rem; font-weight: 600; color: var(--text-strong); line-height: 1.25; }
.fp-net-text small { font-family: var(--font-mono); font-size: .68rem; color: var(--text-muted); line-height: 1.3; }
@media (max-width: 560px) {
  .fp-net-track { grid-template-columns: minmax(0, 1fr); }
}
</style>
