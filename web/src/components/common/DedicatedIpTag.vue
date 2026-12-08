<script setup lang="ts">
import { shallowRef } from 'vue'
import { useI18n } from '@/i18n'
import DedicatedIpTicketDialog, { type TicketOriginRect } from './DedicatedIpTicketDialog.vue'

withDefaults(defineProps<{ compact?: boolean }>(), { compact: false })

const { t } = useI18n()
const open = shallowRef(false)
const originRect = shallowRef<TicketOriginRect | null>(null)
const triggerEl = shallowRef<globalThis.HTMLElement | null>(null)

function inspect(event: globalThis.MouseEvent): void {
  const target = event.currentTarget as globalThis.HTMLElement | null
  triggerEl.value = target
  if (target) {
    const rect = target.getBoundingClientRect()
    originRect.value = { left: rect.left, top: rect.top, width: rect.width, height: rect.height }
  } else {
    originRect.value = null
  }
  open.value = true
}
</script>

<template>
  <span class="dedicated-ip-tag-wrap" @click.stop>
    <UTooltip :text="t('dedicatedIp.inspectLabel')">
      <UButton
        type="button"
        size="xs"
        variant="soft"
        color="neutral"
        icon="i-ph-sketch-logo-duotone"
        class="dedicated-ip-tag"
        :class="{ 'dedicated-ip-tag--compact': compact }"
        :aria-label="t('dedicatedIp.inspectLabel')"
        data-haptic="open"
        @click.stop.prevent="inspect"
      >
        <span v-if="!compact">{{ t('dedicatedIp.badge') }}</span>
      </UButton>
    </UTooltip>
    <DedicatedIpTicketDialog v-model:open="open" :origin-rect="originRect" :trigger-el="triggerEl" />
  </span>
</template>

<style scoped>
.dedicated-ip-tag-wrap { position: relative; z-index: 2; display: inline-flex; align-items: center; flex: none; }
.dedicated-ip-tag {
  position: relative;
  overflow: visible;
  min-height: 1.65rem;
  border-radius: 999px;
  border: 1px solid rgb(232 200 130 / 0.56);
  background: linear-gradient(135deg, rgb(232 200 130 / 0.22), rgb(156 112 36 / 0.16));
  color: #f9e4ad;
  font-size: 0.75rem;
  font-weight: 600;
  box-shadow: inset 0 1px 0 rgb(255 247 218 / 0.28);
  transition: transform var(--press-duration, 150ms) var(--ease-out), border-color 180ms var(--ease-out), box-shadow 180ms var(--ease-out);
}
.dedicated-ip-tag::after { content: ''; position: absolute; inset: -0.6rem; }
.dedicated-ip-tag :deep([data-slot='leadingIcon']) { color: #ffe7a3; font-size: 0.98em; filter: drop-shadow(0 0 6px rgb(246 206 112 / 0.55)); }
.dedicated-ip-tag--compact { min-width: 1.65rem; padding-inline: 0.42rem; }
.dedicated-ip-tag:active:not(:disabled) { transform: scale(var(--press-scale, 0.96)); }
@media (hover: hover) and (pointer: fine) {
  .dedicated-ip-tag:hover {
    border-color: rgb(246 218 148 / 0.86);
    box-shadow: 0 0 16px -4px rgb(232 200 130 / 0.45), inset 0 1px 0 rgb(255 248 224 / 0.42);
  }
}
@media (hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference) {
  .dedicated-ip-tag:hover { transform: translateY(-1px); }
}
</style>
