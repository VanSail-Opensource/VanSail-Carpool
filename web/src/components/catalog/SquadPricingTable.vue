<script setup lang="ts">
import { computed } from 'vue'
import { AnimatePresence, motion } from 'motion-v'

import type { SquadProduct } from '@/api/types'
import { profileTypeMeta } from '@/components/squad-profile/profile'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import SquadPricingCard from './SquadPricingCard.vue'

type SquadType = NonNullable<SquadProduct['profile']>['type']

const props = defineProps<{
  profileType: SquadType
  squads: readonly SquadProduct[]
  selectedIds: readonly string[]
  includedIds: readonly string[]
}>()

const emit = defineEmits<{
  toggle: [id: string]
}>()

const meta = computed(() => profileTypeMeta(props.profileType))
const { reducedMotion } = useMotionPreferences()
const cardEase: [number, number, number, number] = [0.2, 0, 0, 1]
</script>

<template>
  <section class="squad-pricing-table" :class="`squad-pricing-table--${profileType}`">
    <div class="squad-pricing-table__head">
      <span class="squad-pricing-table__icon" aria-hidden="true"><UIcon :name="meta.icon" /></span>
      <h3>{{ $t(meta.labelKey) }}</h3>
      <span class="squad-pricing-table__count">{{ props.squads.length }}</span>
      <span class="squad-pricing-table__rule" aria-hidden="true" />
    </div>
    <motion.div layout class="squad-pricing-grid">
      <AnimatePresence :initial="false" mode="popLayout">
        <motion.div
          v-for="squad in props.squads"
          :key="squad.id"
          layout
          class="squad-pricing-grid__item"
          :initial="reducedMotion ? false : { opacity: 0, y: 8 }"
          :animate="{ opacity: 1, y: 0 }"
          :exit="{ opacity: 0 }"
          :transition="{ duration: reducedMotion ? 0.08 : 0.22, ease: cardEase }"
        >
          <SquadPricingCard
            :squad="squad"
            :selected="props.selectedIds.includes(squad.id)"
            :included="props.includedIds.includes(squad.id)"
            @toggle="emit('toggle', $event)"
          />
        </motion.div>
      </AnimatePresence>
    </motion.div>
  </section>
</template>

<style scoped>
.squad-pricing-table { --group-tone: var(--tone-broadband, var(--accent)); min-width: 0; display: grid; gap: 0.65rem; }
.squad-pricing-table--china_optimized { --group-tone: var(--tone-china, var(--warning)); }
.squad-pricing-table--international_network { --group-tone: var(--tone-international, var(--accent-strong)); }
.squad-pricing-table__head { display: flex; align-items: center; gap: 0.5rem; min-width: 0; }
.squad-pricing-table__icon { display: grid; place-items: center; width: 1.65rem; height: 1.65rem; flex: none; border-radius: var(--radius-chip, 8px); border: 1px solid color-mix(in srgb, var(--group-tone) 32%, var(--line)); background: color-mix(in srgb, var(--group-tone) 12%, var(--surface)); color: var(--group-tone); font-size: 0.92rem; }
.squad-pricing-table__head h3 { margin: 0; color: var(--text-strong); font-size: 0.92rem; font-weight: 650; }
.squad-pricing-table__count { padding: 0.08rem 0.44rem; border-radius: 999px; border: 1px solid var(--line); background: var(--canvas-soft); color: var(--text-muted); font: 600 0.75rem var(--font-mono); font-variant-numeric: tabular-nums; }
.squad-pricing-table__rule { flex: 1; height: 1px; background: color-mix(in srgb, var(--line) 75%, transparent); }
.squad-pricing-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr));
  align-items: stretch;
  gap: 0.7rem;
}
.squad-pricing-grid__item { display: flex; min-width: 0; }
.squad-pricing-grid__item > :deep(.squad-pricing-card) { flex: 1; }
</style>
