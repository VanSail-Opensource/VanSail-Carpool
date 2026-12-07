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
      <UButton type="button" size="xs" variant="soft" color="neutral" icon="i-ph-fingerprint" class="dedicated-ip-tag" :class="{ 'dedicated-ip-tag--compact': compact }" :aria-label="t('dedicatedIp.inspectLabel')" data-haptic="open" @click.stop.prevent="inspect">
        <span v-if="!compact">{{ t('dedicatedIp.badge') }}</span>
      </UButton>
    </UTooltip>
    <DedicatedIpTicketDialog v-model:open="open" :origin-rect="originRect" :trigger-el="triggerEl" />
  </span>
</template>

<style scoped>
.dedicated-ip-tag-wrap { position: relative; z-index: 2; display: inline-flex; align-items: center; flex: none; }
.dedicated-ip-tag { position: relative; min-height: 1.6rem; border-radius: 999px; border: 1px solid rgb(238 197 109 / 0.48); background: linear-gradient(135deg, rgb(240 198 106 / 0.2), rgb(146 102 28 / 0.14)); color: #f6d98f; box-shadow: inset 0 1px 0 rgb(255 244 205 / 0.22); transition: transform 180ms var(--ease-out), border-color 180ms var(--ease-out), box-shadow 180ms var(--ease-out); }
.dedicated-ip-tag::after { content: ''; position: absolute; inset: -0.55rem; }
.dedicated-ip-tag--compact { min-width: 1.6rem; padding-inline: 0.42rem; }
.dedicated-ip-tag:hover { border-color: rgb(246 210 128 / 0.8); box-shadow: 0 0 14px -4px rgb(240 198 106 / 0.45), inset 0 1px 0 rgb(255 246 214 / 0.34); }
@media (prefers-reduced-motion: no-preference) {
  .dedicated-ip-tag:hover { transform: translateY(-1px); }
}
</style>
