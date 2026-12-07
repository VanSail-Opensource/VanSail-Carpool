<script setup lang="ts">
import { computed } from 'vue'
import { AnimatePresence, motion } from 'motion-v'

import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramProtection } from '@/composables/useTelegramProtection'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'

const open = defineModel<boolean>('open', { required: true })

const props = withDefaults(defineProps<{
  title: string
  description: string
  confirmLabel: string
  busy?: boolean
  danger?: boolean
  showClose?: boolean
  centered?: boolean
  error?: string | null
}>(), {
  busy: false,
  danger: false,
  showClose: false,
  centered: true,
  error: null,
})

defineEmits<{ confirm: [] }>()

const { t } = useI18n()
const modalUi = computed(() => ({
  footer: 'justify-end',
  ...(props.centered ? { header: 'tg-overlay-header--centered', wrapper: 'tg-overlay-copy--centered' } : {}),
}))
const workflowState = computed(() => props.busy ? 'processing' : 'confirm')
const { reducedMotion } = useMotionPreferences()
useTelegramProtection(computed(() => open.value && (props.danger || props.busy)))
useTelegramBackButton(computed(() => open.value && !props.busy), () => { open.value = false })
</script>

<template>
  <UModal
    v-model:open="open"
    :description="description"
    :dismissible="!busy"
    :close="showClose"
    :ui="modalUi"
  >
    <template #title>
      <AnimatePresence mode="wait" :initial="false">
        <motion.span :key="workflowState" class="dialog-title" :initial="{ opacity: 0 }" :animate="{ opacity: 1 }" :exit="{ opacity: 0 }" :transition="{ duration: reducedMotion ? 0.08 : 0.16, ease: 'easeOut' }">
          <span class="dialog-badge" :class="{ 'dialog-badge--danger': danger }" aria-hidden="true">
            <UIcon name="i-ph-warning-fill" class="dialog-icon" :class="{ 'dialog-icon--danger': danger }" />
          </span>
          <span>{{ title }}</span>
        </motion.span>
      </AnimatePresence>
    </template>
    <template v-if="error || $slots.default" #body>
      <slot />
      <UAlert v-if="error" role="alert" color="warning" variant="soft" :title="error" :class="{ 'mt-3': Boolean($slots.default) }" />
    </template>
    <template #footer="{ close }">
      <UButton
        :label="t('common.cancel')"
        color="neutral"
        variant="outline"
        class="dialog-action"
        :disabled="busy"
        data-haptic="dismiss"
        @click="close"
      />
      <UButton
        :label="busy ? t('common.working') : confirmLabel"
        :color="danger ? 'error' : 'primary'"
        class="dialog-action"
        :loading="busy"
        :data-haptic="danger ? 'destructive' : 'confirm'"
        @click="$emit('confirm')"
      />
    </template>
  </UModal>
</template>

<style scoped>
.dialog-title { display: inline-flex; align-items: center; gap: 0.65rem; }
.dialog-badge { display: inline-grid; place-items: center; width: 2.1rem; height: 2.1rem; flex: none; border-radius: 9999px; background: var(--warning-soft); color: var(--warning); }
.dialog-badge--danger { background: var(--danger-soft); color: var(--danger); }
.dialog-title .dialog-icon { width: 1.15rem; height: 1.15rem; margin: 0; font-size: 1.15rem; }
.dialog-action { min-height: 44px; transition: transform var(--press-duration, 150ms) ease-out; }
.dialog-action:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
</style>
