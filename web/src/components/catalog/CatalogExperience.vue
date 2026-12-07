<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'
import { motion } from 'motion-v'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'
import { selectionHaptic } from '@/utils/telegram'
import CatalogChunkState from './CatalogChunkState.vue'
import { catalogPages, preloadCatalogPages } from './catalogPages'

const loadBillingDemo = () => import('./BillingDemo.vue')

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const mode = shallowRef<'payg' | 'combo'>('payg')
const direction = shallowRef<1 | -1>(1)
const demoOpen = shallowRef(false)
const demoTrigger = shallowRef<globalThis.HTMLElement | null>(null)
const pillTransition = computed(() => reducedMotion.value
  ? { duration: 0 }
  : { type: 'spring' as const, duration: 0.4, bounce: 0 })
const subtitleKey = computed(() => mode.value === 'payg' ? 'payg.exploreSubtitleTraffic' : 'payg.exploreSubtitleHourly')

function openDemo(event: globalThis.MouseEvent): void {
  demoTrigger.value = event.currentTarget instanceof globalThis.HTMLElement ? event.currentTarget : null
  demoOpen.value = true
}
function preloadDemo(): void { void loadBillingDemo().catch(() => undefined) }
let idle: number | undefined
let timer: ReturnType<typeof globalThis.setTimeout> | undefined
onMounted(() => {
  const warm = () => { void preloadCatalogPages() }
  if (globalThis.requestIdleCallback) idle = globalThis.requestIdleCallback(warm, { timeout: 1200 })
  else timer = globalThis.setTimeout(warm, 100)
})
onScopeDispose(() => {
  if (idle !== undefined) globalThis.cancelIdleCallback?.(idle)
  if (timer !== undefined) globalThis.clearTimeout(timer)
})

function selectMode(next: 'payg' | 'combo'): void {
  if (mode.value === next) return
  selectionHaptic()
  direction.value = next === 'combo' ? 1 : -1
  mode.value = next
}
</script>

<template>
  <div class="page catalog-experience">
    <header class="catalog-experience__hero">
      <div class="catalog-experience__title">
        <span class="catalog-experience__eyebrow"><i aria-hidden="true" />{{ t('payg.exploreEyebrow') }}</span>
        <h1>{{ t('nav.explore') }}</h1>
        <Transition name="catalog-sub" mode="out-in">
          <p :key="mode" class="catalog-experience__subtitle">{{ t(subtitleKey) }}</p>
        </Transition>
      </div>
      <div class="catalog-experience__bar">
        <div class="catalog-experience__modes" role="group" :aria-label="t('payg.mode')">
          <div class="catalog-experience__tab">
            <motion.span
              v-if="mode === 'payg'"
              layout-id="catalog-mode-pill"
              class="catalog-experience__indicator"
              :transition="pillTransition"
              aria-hidden="true"
            />
            <UButton
              color="neutral"
              variant="ghost"
              :icon="mode === 'payg' ? 'i-ph-arrows-down-up-bold' : 'i-ph-arrows-down-up'"
              class="catalog-experience__mode-btn"
              :class="{ 'is-active': mode === 'payg' }"
              :aria-pressed="mode === 'payg'"
              :label="t('payg.title')"
              @click="selectMode('payg')"
            />
          </div>
          <div class="catalog-experience__tab">
            <motion.span
              v-if="mode === 'combo'"
              layout-id="catalog-mode-pill"
              class="catalog-experience__indicator"
              :transition="pillTransition"
              aria-hidden="true"
            />
            <UButton
              color="neutral"
              variant="ghost"
              :icon="mode === 'combo' ? 'i-ph-clock-fill' : 'i-ph-clock'"
              class="catalog-experience__mode-btn"
              :class="{ 'is-active': mode === 'combo' }"
              :aria-pressed="mode === 'combo'"
              :label="t('payg.combo')"
              @click="selectMode('combo')"
            />
          </div>
        </div>
        <UButton
          class="catalog-experience__demo"
          color="neutral"
          variant="soft"
          icon="i-ph-play-circle"
          :label="t('payg.demo.open')"
          :aria-label="t('payg.demo.openFor', { mode: t(mode === 'payg' ? 'payg.title' : 'hourly.title') })"
          data-billing-demo
          data-haptic="open"
          @pointerenter="preloadDemo"
          @focus="preloadDemo"
          @click="openDemo"
        />
      </div>
    </header>
    <div :key="mode" class="catalog-experience__content" :style="{ '--tab-shift': `${direction * 8}px` }">
      <CatalogChunkState :load="mode === 'payg' ? catalogPages.traffic : catalogPages.hourly" />
    </div>
    <CatalogChunkState v-if="demoOpen" :load="loadBillingDemo" v-model:open="demoOpen" :mode="mode === 'payg' ? 'traffic' : 'hourly'" :return-focus="demoTrigger" />
  </div>
</template>

<style scoped>
.catalog-experience { min-width: 0; max-width: var(--page-width-standard); margin-inline: auto; }
.catalog-experience__hero { display: grid; gap: .85rem; margin-bottom: 1rem; }
.catalog-experience__title { display: grid; gap: .32rem; animation: catalog-stage-in 260ms cubic-bezier(.2, 0, 0, 1) both; }
.catalog-experience__eyebrow { display: inline-flex; align-items: center; gap: .4rem; color: var(--accent); font: 600 .75rem var(--font-mono); letter-spacing: .06em; text-transform: uppercase; }
.catalog-experience__eyebrow i { width: .38rem; height: .38rem; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 20%, transparent); }
.catalog-experience__title h1 { margin: 0; font-size: var(--page-title-size); font-weight: 650; letter-spacing: var(--page-title-tracking); line-height: 1.2; text-wrap: balance; color: var(--text-strong); }
.catalog-experience__subtitle { margin: 0; max-width: 56ch; color: var(--text-muted); font-size: .875rem; line-height: 1.5; text-wrap: pretty; }
.catalog-experience__bar { display: flex; flex-wrap: nowrap; align-items: center; gap: .5rem; min-width: 0; animation: catalog-stage-in 260ms 70ms cubic-bezier(.2, 0, 0, 1) both; }
.catalog-experience__modes { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); flex: 1 1 auto; gap: .22rem; min-width: 0; max-width: 26rem; padding: .22rem; border: 1px solid var(--line); border-radius: 999px; background: var(--canvas-soft); box-shadow: inset 0 1px 2px rgb(0 0 0 / .24); }
.catalog-experience__tab { position: relative; min-width: 0; }
.catalog-experience__indicator { position: absolute; inset: 0; z-index: 0; border-radius: 999px; background: var(--surface-raised); border: 1px solid var(--accent-line); box-shadow: inset 0 1px 0 rgb(255 255 255 / .09), 0 4px 12px rgb(0 0 0 / .22); }
.catalog-experience__mode-btn { position: relative; z-index: 1; width: 100%; justify-content: center; min-width: 0; min-height: 44px; border-radius: 999px; color: var(--text-muted); -webkit-tap-highlight-color: transparent; transition: color 150ms cubic-bezier(.2, 0, 0, 1), transform var(--press-duration, 150ms) ease-out; }
.catalog-experience__mode-btn:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.catalog-experience__mode-btn.is-active { color: var(--text-strong); font-weight: 600; }
.catalog-experience__mode-btn.is-active :deep([data-slot='leadingIcon']) { color: var(--accent); }
.catalog-experience__demo { position: relative; flex: 0 0 auto; min-width: 44px; min-height: 44px; height: 44px; margin-inline-start: auto; padding-inline: .85rem .95rem; border: 1px solid var(--accent-line); border-radius: 999px; color: var(--accent-strong); background: color-mix(in srgb, var(--accent-soft) 70%, var(--surface)); -webkit-tap-highlight-color: transparent; transition: background-color 150ms ease-out, border-color 150ms ease-out, transform var(--press-duration, 150ms) ease-out; }
.catalog-experience__demo:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.catalog-experience__demo :deep([data-slot='leadingIcon']) { transform: translateX(0.5px); font-size: 1.15rem; }
.catalog-experience__content { animation: catalog-content-enter 160ms cubic-bezier(.2, 0, 0, 1) both; }
.catalog-sub-enter-active, .catalog-sub-leave-active { transition: opacity 150ms cubic-bezier(.2, 0, 0, 1), transform 150ms cubic-bezier(.2, 0, 0, 1); }
.catalog-sub-enter-from { opacity: 0; transform: translateY(4px); }
.catalog-sub-leave-to { opacity: 0; transform: translateY(-4px); }
@media (hover: hover) and (pointer: fine) {
  .catalog-experience__mode-btn:not(.is-active):hover { color: var(--text); }
  .catalog-experience__demo:hover { border-color: var(--accent); background: color-mix(in srgb, var(--accent-soft) 95%, var(--surface-raised)); }
}
@keyframes catalog-stage-in { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
@keyframes catalog-content-enter { from { opacity: 0; transform: translateX(var(--tab-shift, 8px)); } to { opacity: 1; transform: none; } }
@media (max-width: 560px) {
  .catalog-experience__modes { max-width: none; }
  .catalog-experience__demo { width: 44px; padding: 0; justify-content: center; margin-inline-start: 0; }
  .catalog-experience__demo :deep([data-slot='label']) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
}
@media (max-width: 460px) {
  .catalog-experience__mode-btn { padding-inline: .4rem; line-height: 1.15; }
  .catalog-experience__mode-btn :deep([data-slot='label']) { white-space: normal; font-size: .78rem; }
  .catalog-experience__mode-btn :deep([data-slot='leadingIcon']) { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .catalog-experience__title, .catalog-experience__bar { animation: none; }
  .catalog-experience__content { animation: catalog-content-fade 100ms ease-out both; }
  .catalog-sub-enter-from, .catalog-sub-leave-to { transform: none; }
}
@keyframes catalog-content-fade { from { opacity: 0; } to { opacity: 1; } }
</style>
