<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import type { components } from '@/api/generated'
import type { DeepReadonly } from '@/api/types'
import { useI18n } from '@/i18n'
const props = defineProps<{ decision?: DeepReadonly<components['schemas']['PricingDecision']> | null }>()
const { t } = useI18n()
const expired = shallowRef(false)
watch(() => props.decision?.validUntil, (value, _, cleanup) => {
  const deadline = value ? Date.parse(value) : NaN
  let timer: ReturnType<typeof globalThis.setTimeout> | undefined
  function update(): void {
    const remaining = deadline - Date.now()
    expired.value = !Number.isFinite(remaining) || remaining <= 0
    if (!expired.value) timer = globalThis.setTimeout(update, Math.min(remaining, 2_147_483_647))
  }
  update()
  cleanup(() => { if (timer !== undefined) globalThis.clearTimeout(timer) })
}, { immediate: true })
const state = computed(() => props.decision?.status === 'PENDING' ? 'calculating' : props.decision?.status === 'FAILED' ? 'unavailable' : expired.value || props.decision?.status === 'STALE' ? 'stale' : 'ready')
</script>
<template><small v-if="decision?.dynamicEnabled" class="live-price" :data-state="state">{{ t(`pricing.priceStates.${state}`) }}</small></template>
<style scoped>
.live-price {
  --live-dot: var(--success);
  display: inline-flex;
  align-items: center;
  gap: .32rem;
  margin-top: .18rem;
  padding: .1rem .42rem;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--live-dot) 30%, var(--line));
  background: color-mix(in srgb, var(--live-dot) 10%, var(--canvas-soft));
  color: var(--text-muted);
  font-size: .75rem;
  font-weight: 550;
  line-height: 1.3;
  white-space: nowrap;
}
.live-price::before { content: ''; width: .35rem; height: .35rem; border-radius: 50%; background: var(--live-dot); flex: none; }
.live-price[data-state='calculating'] { --live-dot: var(--accent); }
.live-price[data-state='stale'] { --live-dot: var(--warning); }
.live-price[data-state='unavailable'] { --live-dot: var(--danger); }
</style>
