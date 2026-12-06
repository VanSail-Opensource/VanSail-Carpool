<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'

type SaveState = 'saving' | 'deploying' | 'pending'
const props = defineProps<{ state: SaveState }>()
const { t } = useI18n()
const icon = computed(() => props.state === 'pending' ? 'i-ph-clock-countdown' : props.state === 'deploying' ? 'i-ph-hard-drives' : 'i-ph-path')
</script>

<template>
  <div class="route-save-status" :data-state="state" role="status" aria-live="polite">
    <span class="route-save-status__icon" aria-hidden="true"><UIcon :name="icon" /></span>
    <span class="route-save-status__copy">
      <strong>{{ t(`managedRouting.saveStates.${state}.title`) }}</strong>
      <small>{{ t(`managedRouting.saveStates.${state}.hint`) }}</small>
    </span>
    <span class="route-save-status__track" aria-hidden="true"><span /></span>
  </div>
</template>

<style scoped>
.route-save-status { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; gap: .3rem .65rem; padding: .7rem .8rem; overflow: hidden; border: 1px solid var(--accent-line); border-radius: var(--radius-control); background: color-mix(in srgb, var(--accent-soft) 55%, var(--surface)); }
.route-save-status__icon { grid-row: 1 / 3; display: grid; place-items: center; width: 1.8rem; height: 1.8rem; border: 1px solid var(--accent-line); border-radius: 50%; color: var(--accent); font-size: .95rem; animation: route-save-breathe 1.8s ease-in-out infinite; }
.route-save-status__copy { display: grid; gap: .08rem; min-width: 0; }
.route-save-status__copy strong { font-size: .78rem; font-weight: 600; }
.route-save-status__copy small { color: var(--text-muted); font-size: .7rem; line-height: 1.35; }
.route-save-status__track { grid-column: 1 / -1; height: .18rem; overflow: hidden; border-radius: 999px; background: color-mix(in srgb, var(--accent) 14%, var(--line)); }
.route-save-status__track > span { display: block; width: 42%; height: 100%; border-radius: inherit; background: var(--accent); animation: route-save-scan 1.4s var(--ease-out) infinite; }
.route-save-status[data-state='pending'] .route-save-status__track > span { width: 26%; animation-duration: 2.2s; }
@keyframes route-save-scan { from { transform: translateX(-110%); } to { transform: translateX(260%); } }
@keyframes route-save-breathe { 0%, 100% { opacity: .62; } 50% { opacity: 1; } }
@media (prefers-reduced-motion: reduce) {
  .route-save-status__icon, .route-save-status__track > span { animation: none; }
  .route-save-status__track > span { width: 100%; opacity: .5; }
}
</style>
