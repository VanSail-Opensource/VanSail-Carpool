<script setup lang="ts">
import { computed } from 'vue'
import type { HourlySquad } from '@/api/hourly'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramProtection } from '@/composables/useTelegramProtection'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'
import { useI18n } from '@/i18n'
import { formatMemberMoney } from '@/utils/displayCurrency'
import { formatDateTime } from '@/utils/format'

export interface HourlyDisableOriginRect {
  left: number
  top: number
  width: number
  height: number
}

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  squad: HourlySquad | null
  originRect?: HourlyDisableOriginRect | null
  title: string
  description: string
  confirmLabel: string
  busy?: boolean
  error?: string | null
}>(), { originRect: null, busy: false, error: null })
const emit = defineEmits<{ confirm: [] }>()

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
useTelegramProtection(computed(() => open.value || Boolean(props.busy)))
useTelegramBackButton(computed(() => open.value && !props.busy), () => { open.value = false })
useTelegramVerticalSwipeLock(open)

const modalUi = {
  header: 'tg-overlay-header--centered',
  wrapper: 'tg-overlay-copy--centered',
  body: 'overscroll-contain',
  footer: ['justify-end', 'flex-wrap'].join(' '),
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="title"
    :description="description"
    :dismissible="!busy"
    :close="false"
    :transition="!reducedMotion"
    :ui="modalUi"
  >
    <template #body>
      <div v-if="squad" class="hourly-stop-summary">
        <div class="hourly-stop-summary__head">
          <span class="hourly-stop-summary__icon" aria-hidden="true">
            <UIcon name="i-ph-power" />
          </span>
          <div class="hourly-stop-summary__copy">
            <strong><bdi>{{ squad.squad.name }}</bdi></strong>
            <span>{{ formatMemberMoney(squad.offer.hourlyPrice) }}{{ t('hourly.perHour') }}</span>
          </div>
        </div>
        <p class="hourly-stop-summary__ask">{{ t('hourly.disableAsk', { name: squad.squad.name }) }}</p>
        <p v-if="squad.enrollment?.paidThrough" class="hourly-stop-summary__forfeit">
          <UIcon name="i-ph-calendar-x" aria-hidden="true" />
          <span>{{ t('hourly.disableForfeit', { at: formatDateTime(squad.enrollment.paidThrough) }) }}</span>
        </p>
        <ul class="hourly-stop-summary__points">
          <li style="--point-delay: 0ms">
            <UIcon name="i-ph-prohibit" aria-hidden="true" />
            <span>{{ t('hourly.disableImmediate') }}</span>
          </li>
          <li style="--point-delay: 60ms">
            <UIcon name="i-ph-receipt" aria-hidden="true" />
            <span>{{ t('hourly.disableSettled') }}</span>
          </li>
        </ul>
      </div>
      <UAlert v-if="error" color="warning" variant="soft" :title="error" class="mt-3" />
    </template>
    <template #footer="{ close }">
      <UButton color="neutral" variant="outline" class="hourly-stop-action" :label="t('common.cancel')" :disabled="busy" data-haptic="dismiss" @click="close" />
      <UButton color="error" variant="solid" class="hourly-stop-action" :label="confirmLabel" :loading="busy" :disabled="busy" data-haptic="destructive" @click="emit('confirm')" />
    </template>
  </UModal>
</template>

<style scoped>
.hourly-stop-summary { display: grid; gap: 0.75rem; padding: 0.95rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); }
.hourly-stop-summary__head { display: flex; align-items: center; gap: 0.75rem; }
.hourly-stop-summary__icon { display: grid; place-items: center; width: 2.35rem; height: 2.35rem; border-radius: 50%; flex: none; background: var(--danger-soft); border: 1px solid color-mix(in srgb, var(--danger) 35%, transparent); color: var(--danger); font-size: 1.15rem; }
.hourly-stop-summary__copy { display: grid; gap: 0.14rem; min-width: 0; }
.hourly-stop-summary__copy strong { color: var(--text-strong); font-size: 0.96rem; font-weight: 650; overflow-wrap: anywhere; }
.hourly-stop-summary__copy span { color: var(--text-muted); font: 600 0.78rem var(--font-mono); font-variant-numeric: tabular-nums; }
.hourly-stop-summary__ask { margin: 0; color: var(--text); font-size: 0.85rem; line-height: 1.5; text-wrap: pretty; }
.hourly-stop-summary__forfeit { display: flex; align-items: flex-start; gap: 0.45rem; margin: 0; padding: 0.52rem 0.65rem; border-radius: var(--radius-chip, 8px); border: 1px solid color-mix(in srgb, var(--warning) 32%, var(--line)); background: color-mix(in srgb, var(--warning-soft) 72%, var(--surface)); color: var(--warning); font-size: 0.78rem; line-height: 1.45; font-variant-numeric: tabular-nums; }
.hourly-stop-summary__forfeit :deep(.iconify) { flex: none; margin-top: 0.14rem; font-size: 0.95rem; }
.hourly-stop-summary__points { list-style: none; margin: 0; padding: 0.65rem 0 0; border-top: 1px solid var(--line); display: grid; gap: 0.48rem; }
.hourly-stop-summary__points li { display: flex; align-items: flex-start; gap: 0.45rem; color: var(--text-muted); font-size: 0.8rem; line-height: 1.45; text-wrap: pretty; }
.hourly-stop-summary__points :deep(.iconify) { flex: none; margin-top: 0.16rem; color: var(--warning); font-size: 0.92rem; }
.hourly-stop-action { min-height: 44px; transition: transform var(--press-duration, 150ms) ease-out; }
.hourly-stop-action:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
@media (prefers-reduced-motion: no-preference) {
  .hourly-stop-summary__points li { animation: stop-point-in 200ms cubic-bezier(.2, 0, 0, 1) var(--point-delay, 0ms) both; }
}
@keyframes stop-point-in { from { opacity: 0; transform: translateY(4px); } to { opacity: 1; transform: none; } }
</style>
