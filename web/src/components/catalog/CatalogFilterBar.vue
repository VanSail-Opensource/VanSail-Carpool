<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import { motion } from 'motion-v'
import type { SquadProfile } from '@/api/types'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'
import { selectionHaptic } from '@/utils/telegram'

export type CatalogProfileFilter = 'all' | SquadProfile['type']
export interface CatalogFilterOption {
  value: CatalogProfileFilter
  label: string
  count: number
  icon: string
}

const model = defineModel<CatalogProfileFilter>({ required: true })
const props = defineProps<{
  options: readonly CatalogFilterOption[]
  layoutScope: string
}>()

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const scroller = shallowRef<globalThis.HTMLElement | { $el?: globalThis.HTMLElement | null } | null>(null)
const hasBefore = shallowRef(false)
const hasAfter = shallowRef(false)
const pillTransition = computed(() => reducedMotion.value
  ? { duration: 0 }
  : { type: 'spring' as const, duration: 0.34, bounce: 0 })

function scrollerElement(): globalThis.HTMLElement | null {
  const current = scroller.value
  if (!current) return null
  if (current instanceof globalThis.HTMLElement) return current
  return current.$el instanceof globalThis.HTMLElement ? current.$el : null
}

function syncOverflow(): void {
  const el = scrollerElement()
  if (!el) return
  hasBefore.value = el.scrollLeft > 4
  hasAfter.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 4
}

function select(next: CatalogProfileFilter, event: globalThis.MouseEvent): void {
  if (model.value === next) return
  selectionHaptic()
  model.value = next
  const target = event.currentTarget
  if (target instanceof globalThis.HTMLElement && typeof target.scrollIntoView === 'function') {
    target.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: reducedMotion.value ? 'auto' : 'smooth' })
  }
}

let observer: globalThis.ResizeObserver | undefined
let boundScroller: globalThis.HTMLElement | null = null
onMounted(() => {
  const el = scrollerElement()
  if (!el) return
  boundScroller = el
  syncOverflow()
  el.addEventListener('scroll', syncOverflow, { passive: true })
  if (typeof globalThis.ResizeObserver !== 'undefined') {
    observer = new globalThis.ResizeObserver(syncOverflow)
    observer.observe(el)
  }
})
watch(() => props.options.length, syncOverflow, { flush: 'post' })
onScopeDispose(() => {
  boundScroller?.removeEventListener('scroll', syncOverflow)
  observer?.disconnect()
})
</script>

<template>
  <div class="catalog-filter-wrap" :class="{ 'catalog-filter-wrap--before': hasBefore, 'catalog-filter-wrap--after': hasAfter }">
    <motion.div
      ref="scroller"
      layout-scroll
      class="catalog-filter"
      role="group"
      :aria-label="t('payg.filterLabel')"
    >
      <div v-for="item in props.options" :key="item.value" class="catalog-filter__item">
        <motion.span
          v-if="model === item.value"
          :layout-id="`${props.layoutScope}-filter-pill`"
          class="catalog-filter__pill"
          :style="{ borderRadius: '999px' }"
          :transition="pillTransition"
          aria-hidden="true"
        />
        <UButton
          type="button"
          color="neutral"
          variant="ghost"
          size="sm"
          :icon="item.icon"
          class="catalog-filter__btn"
          :class="{ 'is-active': model === item.value }"
          :aria-pressed="model === item.value"
          @click="select(item.value, $event)"
        >
          <span>{{ item.label }}</span>
          <span class="catalog-filter__count">{{ item.count }}</span>
        </UButton>
      </div>
    </motion.div>
  </div>
</template>

<style scoped>
.catalog-filter-wrap { position: relative; min-width: 0; }
.catalog-filter {
  display: flex;
  align-items: center;
  gap: .35rem;
  min-width: 0;
  overflow-x: auto;
  padding: .25rem .15rem;
  scrollbar-width: none;
  scroll-snap-type: inline proximity;
}
.catalog-filter::-webkit-scrollbar { display: none; }
.catalog-filter-wrap--before .catalog-filter { mask-image: linear-gradient(90deg, transparent, #000 18px); }
.catalog-filter-wrap--after .catalog-filter { mask-image: linear-gradient(90deg, #000 calc(100% - 18px), transparent); }
.catalog-filter-wrap--before.catalog-filter-wrap--after .catalog-filter { mask-image: linear-gradient(90deg, transparent, #000 18px, #000 calc(100% - 18px), transparent); }
.catalog-filter__item { position: relative; flex: 0 0 auto; scroll-snap-align: start; transition: transform var(--press-duration, 150ms) ease-out; }
.catalog-filter__item:active { transform: scale(var(--press-scale, 0.96)); }
.catalog-filter__pill {
  position: absolute;
  inset: 0;
  z-index: 0;
  border-radius: 999px;
  border: 1px solid var(--accent-line);
  background: color-mix(in srgb, var(--accent-soft) 72%, var(--surface-raised));
  box-shadow: inset 0 1px 0 rgb(255 255 255 / .08);
}
.catalog-filter__btn {
  position: relative;
  z-index: 1;
  min-height: 2.25rem;
  padding-inline: .65rem .72rem;
  border-radius: 999px;
  border: 1px solid transparent;
  color: var(--text-muted);
  font-size: .78rem;
  font-weight: 580;
  overflow: visible;
  -webkit-tap-highlight-color: transparent;
  transition: color 150ms cubic-bezier(.2, 0, 0, 1);
}
.catalog-filter__btn::after { content: ''; position: absolute; inset: -4px 0; }
.catalog-filter__btn.is-active { color: var(--text-strong); }
.catalog-filter__btn.is-active :deep([data-slot='leadingIcon']) { color: var(--accent); }
.catalog-filter__count {
  padding: .05rem .36rem;
  border-radius: 999px;
  background: color-mix(in srgb, var(--line) 65%, transparent);
  color: var(--text-muted);
  font: 600 .75rem var(--font-mono);
  font-variant-numeric: tabular-nums;
}
.catalog-filter__btn.is-active .catalog-filter__count {
  background: color-mix(in srgb, var(--accent) 22%, transparent);
  color: var(--accent-strong);
}
@media (hover: hover) and (pointer: fine) {
  .catalog-filter__btn:not(.is-active):hover { color: var(--text); }
}
@media (prefers-reduced-motion: reduce) {
  .catalog-filter__item:active { transform: none; }
}
</style>
