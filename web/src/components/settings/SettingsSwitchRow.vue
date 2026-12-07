<script setup lang="ts">
import { onScopeDispose, shallowRef, useId, watch } from 'vue'
import DedicatedIpTag from '@/components/common/DedicatedIpTag.vue'
import { selectionHaptic } from '@/utils/telegram'

const props = defineProps<{ label: string; description?: string; enabled: boolean; disabled?: boolean; saving?: boolean; dedicated?: boolean }>()
const emit = defineEmits<{ update: [enabled: boolean] }>()
const id = useId()
const pulse = shallowRef(false)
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
    <div class="settings-row__copy">
      <div class="settings-row__heading">
        <label :for="id" class="settings-row__label"><strong>{{ label }}</strong></label>
        <DedicatedIpTag v-if="dedicated" />
      </div>
      <label v-if="description" :for="id" :id="`${id}-hint`" class="settings-row__hint">{{ description }}</label>
    </div>
    <USwitch :id="id" :model-value="enabled" :disabled="disabled || saving" :loading="saving" :aria-label="label" :aria-describedby="description ? `${id}-hint` : undefined" @update:model-value="update(Boolean($event))" />
  </div>
</template>

<style scoped>
.settings-row { position: relative; display: flex; justify-content: space-between; align-items: center; gap: 1rem; min-height: 60px; padding: 0.75rem 0; border-radius: var(--radius-control); }
.settings-row--dedicated { padding-inline-start: 0.75rem; }
.settings-row__copy { min-width: 0; flex: 1; min-height: 44px; display: flex; flex-direction: column; justify-content: center; }
.settings-row__heading { display: flex; flex-wrap: wrap; align-items: center; gap: 0.45rem; }
.settings-row__label { min-width: 0; cursor: pointer; }
.settings-row__label strong { font-size: 0.875rem; font-weight: 600; }
.settings-row__hint { margin: 0.25rem 0 0; color: var(--text-muted); font-size: 0.8rem; line-height: 1.45; cursor: pointer; }
.settings-row :deep([role="switch"]) { position: relative; }
.settings-row :deep([role="switch"])::before { content: ''; position: absolute; width: 44px; height: 44px; top: 50%; left: 50%; transform: translate(-50%, -50%); }
.settings-row--dedicated::before { content: ''; position: absolute; inset-block: 0.55rem; inset-inline-start: 0; width: 2px; border-radius: 999px; background: #e8bb60; opacity: 0.72; }
@media (prefers-reduced-motion: no-preference) {
  .settings-row--pulse { animation: squad-enable 800ms var(--ease-out); }
  .settings-row--pulse :deep([role="switch"]) { animation: squad-enable-switch 800ms var(--ease-out); }
}
@keyframes squad-enable {
  0% { background: color-mix(in srgb, var(--accent) 20%, transparent); box-shadow: 0 0 0 1px color-mix(in srgb, var(--accent) 34%, transparent); }
  100% { background: transparent; box-shadow: 0 0 0 1px transparent; }
}
@keyframes squad-enable-switch {
  0%, 100% { transform: scale(1); }
  35% { transform: scale(1.08); }
}
</style>
