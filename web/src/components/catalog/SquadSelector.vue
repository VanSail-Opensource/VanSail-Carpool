<script setup lang="ts">
import { computed } from 'vue'

import type { SquadProduct } from '@/api/types'
import SquadPricingTable from './SquadPricingTable.vue'

type SquadType = NonNullable<SquadProduct['profile']>['type']

const props = defineProps<{
  squads: readonly SquadProduct[]
  selectedIds: readonly string[]
  includedIds: readonly string[]
  orderedIds: readonly string[]
  hiddenIds?: readonly string[]
}>()

const emit = defineEmits<{
  toggle: [id: string]
}>()

const types: readonly SquadType[] = ['international_network', 'broadband', 'china_optimized']
const squadOrder = computed(() => new Map(props.orderedIds.map((id, index) => [id, index])))
const visibleSquads = computed(() => props.squads
  .filter(squad => squad.profile && !props.includedIds.includes(squad.id) && !props.hiddenIds?.includes(squad.id))
  .map((squad, index) => ({ squad, index }))
  .sort((left, right) => {
    const fallback = props.orderedIds.length
    return (squadOrder.value.get(left.squad.id) ?? fallback + left.index)
      - (squadOrder.value.get(right.squad.id) ?? fallback + right.index)
  })
  .map(row => row.squad))

function squadsFor(type: SquadType): readonly SquadProduct[] {
  return visibleSquads.value.filter(squad => squad.profile?.type === type)
}
</script>

<template>
  <section class="squad-selector">
    <div class="section-heading section-heading--stacked">
      <h2>{{ $t('catalog.optionalSquads') }}</h2>
      <p>{{ $t('catalog.optionalSquadsHint') }}</p>
    </div>
    <div v-if="visibleSquads.length" class="squad-pricing-groups">
      <template v-for="type in types" :key="type">
        <SquadPricingTable
          v-if="squadsFor(type).length"
          :profile-type="type"
          :squads="squadsFor(type)"
          :selected-ids="selectedIds"
          :included-ids="includedIds"
          @toggle="emit('toggle', $event)"
        />
      </template>
    </div>
    <div v-else class="empty-inline squad-selector__empty">
      <span class="squad-selector__empty-icon" aria-hidden="true"><UIcon name="i-ph-stack" /></span>
      <div>
        <h3>{{ $t('catalog.noSquads') }}</h3>
        <p>{{ $t('catalog.noSquadsHint') }}</p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.squad-pricing-groups { display: grid; gap: 1.2rem; }
.squad-selector__empty { display: grid; justify-items: center; gap: 0.55rem; padding: 1.65rem 1.2rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--canvas-soft); text-align: center; }
.squad-selector__empty-icon { display: grid; place-items: center; width: 2.6rem; height: 2.6rem; border-radius: 50%; border: 1px solid var(--accent-line); background: var(--accent-soft); color: var(--accent-strong); font-size: 1.2rem; }
.squad-selector__empty h3 { margin: 0; color: var(--text-strong); font-size: 0.94rem; font-weight: 650; }
.squad-selector__empty p { margin: 0.25rem 0 0; color: var(--text-muted); font-size: 0.82rem; line-height: 1.5; text-wrap: pretty; }
@media (min-width: 900px) {
  .squad-pricing-groups { gap: 1rem; }
}
</style>
