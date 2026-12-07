<script setup lang="ts">
import { computed } from 'vue'
import type { PAYGSquad } from '@/api/payg'
import { useI18n } from '@/i18n'

const props = defineProps<{ status: PAYGSquad['status'] }>()
const { t } = useI18n()

const meta = computed(() => {
  if (props.status === 'available') return { tone: 'green', icon: 'i-ph-check-circle-fill' }
  if (props.status === 'insufficient_balance') return { tone: 'red', icon: 'i-ph-warning-circle-fill' }
  if (['disabled', 'combo_covered', 'queued_combo'].includes(props.status)) return { tone: 'grey', icon: 'i-ph-minus-circle-fill' }
  return { tone: 'yellow', icon: 'i-ph-clock-fill' }
})
</script>

<template>
  <UPopover>
    <UButton
      type="button"
      color="neutral"
      variant="ghost"
      class="payg-status-trigger"
      :aria-label="t(`payg.status.${status}`)"
      data-haptic="open"
    >
      <span class="payg-status-dot" :class="`payg-status-dot--${meta.tone}`" aria-hidden="true" />
    </UButton>
    <template #content>
      <div class="payg-status-popover" :class="`payg-status-popover--${meta.tone}`">
        <span class="payg-status-popover__icon" aria-hidden="true"><UIcon :name="meta.icon" /></span>
        <div class="payg-status-popover__copy">
          <strong>{{ t(`payg.status.${status}`) }}</strong>
          <p>{{ t(`payg.statusDetail.${status}`) }}</p>
        </div>
      </div>
    </template>
  </UPopover>
</template>

<style scoped>
.payg-status-trigger {
  position: relative;
  display: inline-grid;
  place-items: center;
  width: 1.75rem;
  height: 1.75rem;
  min-width: 1.75rem;
  min-height: 1.75rem;
  border: 0;
  padding: 0;
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
  flex: none;
  overflow: visible;
  -webkit-tap-highlight-color: transparent;
  transition: background-color 150ms ease-out, transform var(--press-duration, 150ms) ease-out;
}
.payg-status-trigger::after { content: ''; position: absolute; inset: -0.55rem; }
.payg-status-trigger:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.payg-status-trigger:not(:disabled):active { background: var(--surface-raised); transform: scale(var(--press-scale, 0.96)); }
.payg-status-dot { display: block; width: .5rem; height: .5rem; border-radius: 50%; background: var(--dot-color); box-shadow: 0 0 0 3px color-mix(in srgb, var(--dot-color) 22%, transparent); }
.payg-status-dot--green { --dot-color: var(--success); }
.payg-status-dot--grey { --dot-color: var(--text-faint); }
.payg-status-dot--red { --dot-color: var(--danger); }
.payg-status-dot--yellow { --dot-color: var(--warning); }
.payg-status-popover { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: start; gap: .55rem; max-width: 19rem; padding: .7rem .85rem; }
.payg-status-popover__icon { display: grid; place-items: center; width: 1.6rem; height: 1.6rem; border-radius: var(--radius-chip, 8px); font-size: .95rem; background: color-mix(in srgb, var(--pop-tone) 16%, var(--canvas-soft)); color: var(--pop-tone); }
.payg-status-popover__copy { display: grid; gap: .18rem; min-width: 0; }
.payg-status-popover__copy strong { color: var(--text-strong); font-size: .82rem; font-weight: 650; line-height: 1.3; }
.payg-status-popover__copy p { margin: 0; color: var(--text-muted); font-size: .78rem; line-height: 1.45; text-wrap: pretty; }
.payg-status-popover--green { --pop-tone: var(--success); }
.payg-status-popover--grey { --pop-tone: var(--text-faint); }
.payg-status-popover--red { --pop-tone: var(--danger); }
.payg-status-popover--yellow { --pop-tone: var(--warning); }
@media (hover: hover) and (pointer: fine) {
  .payg-status-trigger:hover { background: color-mix(in srgb, var(--surface-hover) 70%, transparent); }
}
</style>
