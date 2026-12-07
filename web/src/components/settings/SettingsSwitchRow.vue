<script setup lang="ts">
import { onScopeDispose, ref, useId, watch } from 'vue'
import { selectionHaptic } from '@/utils/telegram'

const props = defineProps<{ label: string; description?: string; enabled: boolean; disabled?: boolean; saving?: boolean; dedicated?: boolean }>()
const emit = defineEmits<{ update: [enabled: boolean] }>()
const id = useId()
const pulse = ref(false)
let timer: ReturnType<typeof globalThis.setTimeout> | undefined
watch(() => props.enabled, (next, previous) => {
  if (!next || previous) return
  pulse.value = true
  if (timer) globalThis.clearTimeout(timer)
  timer = globalThis.setTimeout(() => { pulse.value = false }, 900)
})
onScopeDispose(() => { if (timer) globalThis.clearTimeout(timer) })
function update(enabled: boolean): void { selectionHaptic(); emit('update', enabled) }
</script>

<template>
  <div class="settings-row" :class="{ 'settings-row--pulse': pulse, 'settings-row--dedicated': dedicated }">
    <label :for="id" class="settings-row__copy">
      <strong>{{ label }}<UBadge v-if="dedicated" size="sm" class="settings-row__dedicated" color="info" variant="subtle" icon="i-ph-fingerprint" :label="$t('settings.combo.dedicatedIp')" /></strong>
      <span v-if="description" :id="`${id}-hint`">{{ description }}</span>
    </label>
    <USwitch :id="id" :model-value="enabled" :disabled="disabled || saving" :loading="saving" :aria-label="label" :aria-describedby="description ? `${id}-hint` : undefined" @update:model-value="update(Boolean($event))" />
  </div>
</template>

<style scoped>
.settings-row { position: relative; display: flex; justify-content: space-between; align-items: center; gap: 1rem; min-height: 60px; padding: 0.75rem 0; border-radius: var(--radius-control); }
.settings-row__copy { min-width: 0; flex: 1; min-height: 44px; display: flex; flex-direction: column; justify-content: center; cursor: pointer; }
.settings-row__copy strong { display: flex; flex-wrap: wrap; align-items: center; gap: 0.35rem; font-size: 0.875rem; font-weight: 600; }
.settings-row__copy span { margin: 0.25rem 0 0; color: var(--text-muted); font-size: 0.8rem; line-height: 1.45; }
.settings-row__dedicated { flex: none; }
.settings-row :deep([role="switch"]) { position: relative; }
.settings-row :deep([role="switch"])::before { content: ''; position: absolute; width: 44px; height: 44px; top: 50%; left: 50%; transform: translate(-50%, -50%); }
.settings-row--pulse { animation: squad-enable 800ms var(--ease-out); }
.settings-row--pulse :deep([role="switch"]) { animation: squad-enable-switch 800ms var(--ease-out); }
.settings-row--dedicated::before { content: ''; position: absolute; inset-block: 0.35rem; inset-inline-start: -0.6rem; width: 2px; border-radius: 999px; background: var(--info, var(--accent)); opacity: 0.7; }
@keyframes squad-enable {
  0% { background: color-mix(in srgb, var(--accent) 20%, transparent); box-shadow: 0 0 0 1px color-mix(in srgb, var(--accent) 34%, transparent); }
  100% { background: transparent; box-shadow: 0 0 0 1px transparent; }
}
@keyframes squad-enable-switch {
  0%, 100% { transform: scale(1); }
  35% { transform: scale(1.08); }
}
@media (prefers-reduced-motion: reduce) {
  .settings-row--pulse, .settings-row--pulse :deep([role="switch"]) { animation: none; }
}
</style>
