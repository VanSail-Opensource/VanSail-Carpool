<script setup lang="ts">
import { useI18n } from '@/i18n'

defineProps<{ chapters: readonly { icon: string; label: string }[]; step: number; progress: number; elapsed: number; duration: number; playing: boolean; reducedMotion: boolean }>()
const emit = defineEmits<{ select: [step: number]; seek: [progress: number]; toggle: []; replay: [] }>()
const { locale, t } = useI18n()
function clock(milliseconds: number): string {
  const seconds = Math.floor(milliseconds / 1000)
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}
function seek(value: number | undefined) { if (value !== undefined) emit('seek', value / 1000) }
</script>

<template>
  <div class="demo-transport">
    <div class="demo-transport__timeline">
      <UButton
        v-if="!reducedMotion"
        square
        color="neutral"
        variant="soft"
        class="demo-transport__btn"
        :aria-label="t(playing ? 'payg.demo.pause' : 'payg.demo.play')"
        :title="t(playing ? 'payg.demo.pause' : 'payg.demo.play')"
        data-haptic="action"
        @click="emit('toggle')"
      >
        <span class="demo-transport__swap" aria-hidden="true">
          <Transition name="demo-play-swap" mode="out-in">
            <UIcon v-if="playing" key="pause" name="i-ph-pause-fill" />
            <UIcon v-else key="play" name="i-ph-play-fill" class="demo-transport__play-glyph" />
          </Transition>
        </span>
      </UButton>
      <USlider class="demo-transport__seek" :min="0" :max="1000" :step="1" :model-value="Math.round(progress * 1000)" :aria-label="t('payg.demo.seek')" :aria-valuetext="`${clock(elapsed)} / ${clock(duration)}`" :ui="{ root: 'min-h-11', track: 'h-1', thumb: 'size-3.5' }" @update:model-value="seek" />
      <span class="demo-transport__clock" aria-hidden="true">{{ clock(elapsed) }}<span> / {{ clock(duration) }}</span></span>
      <UButton square color="neutral" variant="ghost" icon="i-ph-arrow-counter-clockwise-bold" class="demo-transport__btn" :aria-label="t('payg.demo.replay')" :title="t('payg.demo.replay')" data-haptic="refresh" @click="emit('replay')" />
    </div>
    <nav v-memo="[chapters, step, locale]" class="demo-transport__chapters" :aria-label="t('payg.demo.steps')">
      <UButton
        v-for="(chapter, index) in chapters"
        :key="chapter.label"
        square
        color="neutral"
        variant="ghost"
        :icon="chapter.icon"
        class="demo-transport__chapter"
        :aria-label="chapter.label"
        :title="chapter.label"
        :aria-current="index === step ? 'step' : undefined"
        :class="{ 'is-current': index === step, 'is-complete': index < step }"
        :data-demo-step="index"
        data-haptic="navigate"
        @click="emit('select', index)"
      />
    </nav>
  </div>
</template>

<style scoped>
.demo-transport { display: grid; gap: .45rem; min-width: 0; border-top: 1px solid var(--line); padding-top: .65rem; }
.demo-transport__timeline { display: flex; align-items: center; gap: .6rem; min-width: 0; }
.demo-transport__timeline :deep(button), .demo-transport__chapters :deep(button) { flex: none; min-width: 44px; min-height: 44px; border-radius: var(--radius-control); }
.demo-transport__btn, .demo-transport__chapter { -webkit-tap-highlight-color: transparent; transition: background-color 150ms ease-out, border-color 150ms ease-out, color 150ms ease-out, transform var(--press-duration, 150ms) ease-out; }
.demo-transport__btn:not(:disabled):active, .demo-transport__chapter:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.demo-transport__swap { display: inline-grid; place-items: center; width: 1.1em; height: 1.1em; }
.demo-transport__play-glyph { transform: translateX(1px); }
.demo-play-swap-enter-active, .demo-play-swap-leave-active { transition: transform 300ms cubic-bezier(.2, 0, 0, 1), opacity 240ms ease-out, filter 260ms ease-out; }
.demo-play-swap-enter-from, .demo-play-swap-leave-to { opacity: 0; transform: scale(0.25); filter: blur(4px); }
.demo-transport__seek { min-width: 0; flex: 1; width: 100%; height: 44px; cursor: pointer; }
.demo-transport__clock { flex: none; color: var(--text); font: .75rem var(--font-mono); font-variant-numeric: tabular-nums; }
.demo-transport__clock > span { color: var(--text-faint); }
.demo-transport__chapters {
  display: flex;
  justify-content: safe center;
  gap: .24rem;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: thin;
  mask-image: linear-gradient(90deg, transparent, #000 12px, #000 calc(100% - 12px), transparent);
  padding-inline: 8px;
}
.demo-transport__chapter { border: 1px solid transparent; }
.demo-transport__chapters .is-current { color: var(--accent-strong); border-color: var(--accent-line); background: var(--accent-soft); }
.demo-transport__chapters .is-complete { color: var(--accent); }
@media (max-width: 380px) { .demo-transport__timeline { gap: .25rem; } .demo-transport__clock > span { display: none; } }
@media (prefers-reduced-motion: reduce) {
  .demo-play-swap-enter-active, .demo-play-swap-leave-active { transition: opacity 120ms ease-out; }
  .demo-play-swap-enter-from, .demo-play-swap-leave-to { transform: none; filter: none; }
}
</style>
