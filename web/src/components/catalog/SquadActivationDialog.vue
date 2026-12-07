<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'

import type { SquadProduct } from '@/api/types'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'
import { hideTelegramKeyboard } from '@/utils/telegramCapabilities'

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{ squad: SquadProduct | null; busy?: boolean; error?: string | null }>(), { busy: false, error: null })
const emit = defineEmits<{ submit: [code: string]; cancel: [] }>()
const code = shallowRef('')
const showCode = shallowRef(false)

watch(open, (visible) => {
  showCode.value = false
  if (visible) code.value = ''
  else hideTelegramKeyboard()
})

function submit(): void {
  const value = code.value.trim()
  if (!value || props.busy) return
  hideTelegramKeyboard()
  emit('submit', value)
}

function cancel(close?: () => void): void {
  hideTelegramKeyboard()
  emit('cancel')
  if (close) close()
  else open.value = false
}

useTelegramBackButton(computed(() => open.value && !props.busy), () => cancel())
useTelegramVerticalSwipeLock(open)
</script>

<template>
  <UModal v-model:open="open" :title="$t('catalog.activationTitle')" :description="$t('catalog.activationDescription')" :dismissible="false" :close="false" :ui="{ header: 'tg-overlay-header--centered', wrapper: 'tg-overlay-copy--centered', body: 'overscroll-contain' }">
    <template #body>
      <div class="activation-dialog__heading">
        <span class="activation-dialog__icon" aria-hidden="true"><UIcon name="i-ph-lock-key" /></span>
        <div class="activation-dialog__target">
          <strong><bdi>{{ props.squad?.name }}</bdi></strong>
          <span class="activation-dialog__badge">{{ $t('catalog.activationBadge') }}</span>
        </div>
      </div>
      <UFormField :label="$t('catalog.activationCodeLabel')" :description="$t('catalog.activationCodeHint')">
        <UInput
          v-model="code"
          :type="showCode ? 'text' : 'password'"
          :placeholder="$t('catalog.activationCodePlaceholder')"
          autocomplete="one-time-code"
          inputmode="text"
          :disabled="busy"
          autofocus
          class="w-full activation-dialog__input"
          @keydown.enter.prevent="submit"
        >
          <template #trailing>
            <UButton
              type="button"
              color="neutral"
              variant="ghost"
              size="xs"
              square
              class="activation-dialog__reveal"
              :aria-label="showCode ? $t('catalog.activationHideCode') : $t('catalog.activationShowCode')"
              :aria-pressed="showCode"
              :disabled="busy"
              @click="showCode = !showCode"
            >
              <span class="activation-dialog__swap" aria-hidden="true">
                <Transition name="code-eye-swap" mode="out-in">
                  <UIcon v-if="showCode" key="hide" name="i-ph-eye-slash" />
                  <UIcon v-else key="show" name="i-ph-eye" />
                </Transition>
              </span>
            </UButton>
          </template>
        </UInput>
      </UFormField>
      <UAlert v-if="error" color="warning" variant="soft" :title="error" class="mt-4" />
    </template>
    <template #footer="{ close }">
      <UButton color="neutral" variant="outline" class="activation-dialog__action" :label="$t('common.cancel')" :disabled="busy" data-haptic="dismiss" @click="cancel(close)" />
      <UButton color="primary" variant="solid" class="activation-dialog__action" :label="$t('catalog.activationContinue')" :disabled="!code.trim() || busy" :loading="busy" data-haptic="confirm" @click="submit" />
    </template>
  </UModal>
</template>

<style scoped>
.activation-dialog__heading { display: flex; align-items: center; gap: 0.7rem; margin-bottom: 1rem; padding: 0.72rem 0.85rem; border: 1px solid var(--line); border-radius: var(--radius-inner, 12px); background: var(--canvas-soft); color: var(--text-strong); }
.activation-dialog__icon { display: grid; place-items: center; width: 2.2rem; height: 2.2rem; border-radius: var(--radius-chip, 8px); border: 1px solid color-mix(in srgb, var(--warning) 32%, var(--line)); background: var(--warning-soft); color: var(--warning); font-size: 1.1rem; flex: none; }
.activation-dialog__target { display: grid; gap: 0.16rem; min-width: 0; }
.activation-dialog__target strong { font-size: 0.94rem; font-weight: 650; overflow-wrap: anywhere; }
.activation-dialog__badge { width: fit-content; color: var(--warning); font: 600 0.75rem var(--font-mono); }
.activation-dialog__input :deep(input) { font-size: 1rem; }
.activation-dialog__reveal { transition: transform var(--press-duration, 150ms) ease-out; }
.activation-dialog__reveal:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.activation-dialog__swap { display: inline-grid; place-items: center; width: 1.05rem; height: 1.05rem; }
.code-eye-swap-enter-active, .code-eye-swap-leave-active { transition: transform 260ms cubic-bezier(.2, 0, 0, 1), opacity 200ms ease-out, filter 220ms ease-out; }
.code-eye-swap-enter-from, .code-eye-swap-leave-to { opacity: 0; transform: scale(.25); filter: blur(4px); }
.activation-dialog__action { min-height: 44px; transition: transform var(--press-duration, 150ms) ease-out; }
.activation-dialog__action:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
@media (prefers-reduced-motion: reduce) {
  .code-eye-swap-enter-active, .code-eye-swap-leave-active { transition: opacity 120ms ease-out; }
  .code-eye-swap-enter-from, .code-eye-swap-leave-to { transform: none; filter: none; }
}
</style>
