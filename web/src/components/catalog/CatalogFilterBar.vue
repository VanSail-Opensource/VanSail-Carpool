<script setup lang="ts">
import { computed } from 'vue'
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
const pillTransition = computed(() => reducedMotion.value
  ? { duration: 0 }
  : { type: 'spring' as const, duration: 0.34, bounce: 0 })

function select(next: CatalogProfileFilter): void {
  if (model.value === next) return
  selectionHaptic()
  model.value = next
}
</script>

<template>
  <div class="catalog-filter" role="group" :aria-label="t('payg.filterLabel')">
    <div v-for="item in props.options" :key="item.value" class="catalog-filter__item">
      <motion.span
        v-if="model === item.value"
        :layout-id="`${props.layoutScope}-filter-pill`"
        class="catalog-filter__pill"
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
        @click="select(item.value)"
      >
        <span>{{ item.label }}</span>
        <span class="catalog-filter__count">{{ item.count }}</span>
      </UButton>
    </div>
  </div>
</template>

<style scoped>
.catalog-filter {
  display: flex;
  align-items: center;
  gap: .35rem;
  min-width: 0;
  overflow-x: auto;
  padding: .25rem .15rem;
  scrollbar-width: none;
  mask-image: linear-gradient(90deg, #000 calc(100% - 16px), transparent);
}
.catalog-filter::-webkit-scrollbar { display: none; }
.catalog-filter__item { position: relative; flex: 0 0 auto; }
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
  font-weight: 550;
  overflow: visible;
  -webkit-tap-highlight-color: transparent;
  transition: color 150ms cubic-bezier(.2, 0, 0, 1), transform var(--press-duration, 150ms) ease-out;
}
.catalog-filter__btn::after { content: ''; position: absolute; inset: -4px 0; }
.catalog-filter__btn:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.catalog-filter__btn.is-active { color: var(--text-strong); font-weight: 600; }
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
</style>
