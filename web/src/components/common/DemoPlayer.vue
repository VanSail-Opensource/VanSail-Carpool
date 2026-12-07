<script setup lang="ts">
import { computed } from 'vue'
import { useIllustrationPlayback } from '@/composables/useIllustrationPlayback'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'
import { useI18n } from '@/i18n'
import DemoTransport from './DemoTransport.vue'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  title: string
  description: string
  chapters: readonly { icon: string; label: string; caption?: string; detail?: string; points?: readonly { icon: string; label: string }[] }[]
  interval?: number
  resetKey?: string
  returnFocus?: globalThis.HTMLElement | null
  contentClass?: string
  billingMode?: string
}>()
const emit = defineEmits<{ replay: [] }>()
const { t } = useI18n()
const playback = useIllustrationPlayback({ active: () => open.value, stepCount: () => props.chapters.length, resetKey: () => props.resetKey, interval: () => props.interval ?? 3200 })
const { step, phase, progress, elapsed, duration, playing, reducedMotion } = playback
const current = computed(() => props.chapters[step.value] ?? props.chapters[0])
useTelegramBackButton(computed(() => open.value), () => { open.value = false })
useTelegramVerticalSwipeLock(open)
function restoreFocus(event: globalThis.Event): void {
  if (!props.returnFocus?.isConnected) return
  event.preventDefault()
  props.returnFocus.focus({ preventScroll: true })
}
function replay(): void { emit('replay'); playback.replay() }
const modalUi = {
  content: 'sm:max-w-2xl',
  body: ['p-4', 'sm:p-6', 'overscroll-contain'].join(' '),
  description: 'sr-only',
}
</script>

<template>
  <UModal v-model:open="open" :title="title" :description="description" :content="{ onCloseAutoFocus: restoreFocus }" :transition="!reducedMotion" :close="{ 'aria-label': t('common.close') }" :ui="modalUi">
    <template #body>
      <div class="demo-player" :class="contentClass" :data-demo-playing="playing" :data-demo-duration="duration" :data-billing-mode="billingMode">
        <div class="demo-player__film">
          <slot :step="step" :phase="phase" :reduced-motion="reducedMotion" :playing="playing" :select-step="playback.selectStep" />
          <div v-memo="[current, step, chapters.length]" class="demo-player__story" role="status" aria-live="polite" aria-atomic="true">
            <div v-if="current" class="demo-player__caption-row">
              <p class="demo-player__caption"><UIcon :name="current.icon" aria-hidden="true" /><span>{{ current.caption ?? current.label }}</span></p>
              <span class="demo-player__counter">{{ t('payg.demo.chapterCounter', { current: step + 1, total: chapters.length }) }}</span>
            </div>
            <ul v-if="current?.points?.length" class="demo-player__points"><li v-for="point in current.points" :key="point.label"><UIcon :name="point.icon" aria-hidden="true" /><span>{{ point.label }}</span></li></ul>
            <p v-if="current?.detail" class="demo-player__detail">{{ current.detail }}</p>
          </div>
        </div>
        <slot name="controls" :step="step" :phase="phase" :reduced-motion="reducedMotion" :select-step="playback.selectStep" />
        <DemoTransport :chapters="chapters" :step="step" :progress="progress" :elapsed="elapsed" :duration="duration" :playing="playing" :reduced-motion="reducedMotion" @select="playback.selectStep" @seek="playback.seek" @toggle="playback.toggle" @replay="replay" />
        <slot name="details" :step="step" />
      </div>
    </template>
  </UModal>
</template>

<style scoped>
.demo-player { display: grid; gap: .78rem; min-width: 0; }
.demo-player__film { min-width: 0; overflow: hidden; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--canvas-soft); }
.demo-player__story { display: grid; gap: .62rem; padding: .95rem 1rem; border-top: 1px solid var(--line); background: var(--surface); }
.demo-player__caption-row { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-width: 0; }
.demo-player__caption { display: flex; align-items: center; gap: .5rem; margin: 0; min-height: 1.9rem; color: var(--text-strong); font-size: 1rem; font-weight: 650; line-height: 1.35; letter-spacing: -.02em; text-wrap: balance; }
.demo-player__caption :deep(.iconify) { flex: none; color: var(--accent); font-size: 1.2rem; }
.demo-player__counter { flex: none; padding: .12rem .48rem; border-radius: 999px; border: 1px solid var(--line); background: var(--canvas-soft); color: var(--text-muted); font: 600 .75rem var(--font-mono); font-variant-numeric: tabular-nums; }
.demo-player__points { display: flex; flex-wrap: wrap; gap: .4rem .55rem; padding: 0; margin: 0; list-style: none; }
.demo-player__points li { display: inline-flex; align-items: center; gap: .34rem; min-width: 0; max-width: 100%; padding: .28rem .56rem; border-radius: var(--radius-chip, 8px); border: 1px solid color-mix(in srgb, var(--line) 78%, transparent); background: var(--canvas-soft); color: var(--text); font-size: .75rem; line-height: 1.35; }
.demo-player__points :deep(.iconify) { flex: none; color: var(--accent); font-size: .92rem; }
.demo-player__detail { margin: 0; color: var(--text-muted); font-size: .8125rem; line-height: 1.5; text-wrap: pretty; overflow-wrap: anywhere; }
@media (max-width: 420px) { .demo-player__story { padding: .85rem; gap: .52rem; } .demo-player__points { gap: .35rem; } .demo-player__caption { font-size: .92rem; } }
</style>
