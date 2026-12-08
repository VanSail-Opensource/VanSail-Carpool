<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { paygApi } from '@/api/payg'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { useSubscriptionData } from '@/components/subscription/useSubscriptionData'
import { useI18n } from '@/i18n'
import { usePreferencesStore } from '@/stores/preferences'
import { buildCatalogFilterOptions } from './catalogFilter'
import CatalogFilterBar, { type CatalogProfileFilter } from './CatalogFilterBar.vue'
import PAYGSquadCard from './PAYGSquadCard.vue'
import PAYGSummary from './PAYGSummary.vue'

const { t } = useI18n()
const preferences = usePreferencesStore()
const { value: data, loading, error, refresh } = useSubscriptionData(paygApi.get, 15_000, 'payg.loadFailed', undefined, '/api/v1/payg')
const squads = computed(() => data.value?.squads.filter(item => item.squad.paygState !== 'hidden') ?? [])
const activeFilter = shallowRef<CatalogProfileFilter>('all')
const filterChanged = shallowRef(false)
const readyCount = computed(() => squads.value.filter(item => item.status === 'available').length)
const filterOptions = computed(() => buildCatalogFilterOptions(squads.value.map(item => item.squad.profile), t))
watch(filterOptions, (options) => {
  if (activeFilter.value !== 'all' && !options.some(option => option.value === activeFilter.value)) activeFilter.value = 'all'
})
watch(activeFilter, () => { filterChanged.value = true })
const filteredSquads = computed(() => activeFilter.value === 'all'
  ? squads.value
  : squads.value.filter(item => item.squad.profile?.type === activeFilter.value))
const totalTraffic = computed<bigint>(() => {
  let sum = 0n
  for (const item of squads.value) {
    try {
      const value = BigInt(item.trafficBytes)
      if (value > 0n) sum += value
    } catch {
      // Ignore malformed historical values.
    }
  }
  return sum
})
function shareRatioFor(bytes: string): number | null {
  if (totalTraffic.value <= 0n) return null
  try {
    const value = BigInt(bytes)
    if (value <= 0n) return 0
    return Math.min(1, Number((value * 1000n) / totalTraffic.value) / 1000)
  } catch {
    return null
  }
}
const emit = defineEmits<{ ready: [value: boolean] }>()
watch(loading, value => emit('ready', !value), { immediate: true })
</script>

<template>
  <section class="payg-page">
    <InlineNotice v-if="preferences.value?.paygEnabled === false" tone="info">{{ t('payg.disabled') }}</InlineNotice>
    <div v-if="error" class="payg-page__error">
      <InlineNotice tone="warning">{{ error }}</InlineNotice>
      <UButton color="neutral" variant="outline" icon="i-ph-arrow-clockwise" class="payg-page__retry" :label="t('common.tryAgain')" data-haptic="retry" @click="refresh()" />
    </div>
    <div v-if="loading" class="payg-page__loading">
      <span class="sr-only" role="status">{{ $t('common.loading') }}</span>
      <SkeletonBlock height="6.2rem" />
      <div class="payg-page__grid"><SkeletonBlock v-for="index in 3" :key="index" height="10.5rem" /></div>
    </div>
    <template v-else-if="data">
      <div v-if="!squads.length" class="payg-page__empty">
        <span class="payg-page__empty-icon" aria-hidden="true"><UIcon name="i-ph-arrows-down-up" /></span>
        <h3>{{ t('payg.empty') }}</h3>
        <p>{{ t('payg.emptyHint') }}</p>
      </div>
      <template v-else>
        <PAYGSummary :traffic-bytes="data.trafficBytes" :spent="data.spent" :balance="data.balance" :squad-count="squads.length" :ready-count="readyCount" />
        <CatalogFilterBar v-if="filterOptions.length > 2" v-model="activeFilter" :options="filterOptions" layout-scope="payg" />
        <Transition name="catalog-grid-swap" mode="out-in">
          <div v-if="!filteredSquads.length" key="empty" class="payg-page__filtered-empty">
            <p>{{ t('payg.filterEmpty') }}</p>
            <UButton color="neutral" variant="soft" size="sm" :label="t('payg.filterReset')" @click="activeFilter = 'all'" />
          </div>
          <div v-else :key="activeFilter" class="payg-page__grid" :class="{ 'payg-page__grid--content': !filterChanged }">
            <PAYGSquadCard
              v-for="(item, index) in filteredSquads"
              :key="item.squad.id"
              :item="item"
              :share-ratio="shareRatioFor(item.trafficBytes)"
              :style="!filterChanged ? { '--entry-delay': `${Math.min(index, 5) * 42}ms` } : undefined"
            />
          </div>
        </Transition>
        <p class="payg-page__terms"><UIcon name="i-ph-info" aria-hidden="true" /><span>{{ t('payg.billingFootnote') }}</span></p>
      </template>
    </template>
  </section>
</template>

<style scoped>
.payg-page { display: grid; gap: .75rem; min-width: 0; }
.payg-page__loading { display: grid; gap: .75rem; }
.payg-page__grid { display: grid; gap: .7rem; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); align-items: stretch; }
.payg-page__empty, .payg-page__filtered-empty {
  display: grid;
  justify-items: center;
  gap: .5rem;
  padding: 2rem 1.25rem;
  border: 1px solid var(--line);
  border-radius: var(--radius-panel);
  background: var(--surface);
  text-align: center;
}
.payg-page__empty-icon { display: grid; place-items: center; width: 2.75rem; height: 2.75rem; border-radius: 50%; border: 1px solid var(--accent-line); background: var(--accent-soft); color: var(--accent-strong); font-size: 1.25rem; }
.payg-page__empty h3 { margin: 0; color: var(--text-strong); font-size: .96rem; font-weight: 650; }
.payg-page__empty p, .payg-page__filtered-empty p { margin: 0; max-width: 40ch; color: var(--text-muted); font-size: .82rem; line-height: 1.5; text-wrap: pretty; }
.payg-page__error { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .6rem; padding: .85rem .95rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.payg-page__retry { min-height: 44px; transition: transform var(--press-duration, 150ms) ease-out; }
.payg-page__retry:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.payg-page__terms { display: inline-flex; align-items: flex-start; gap: .4rem; margin: .15rem 0 0; color: var(--text-muted); font-size: .78rem; line-height: 1.5; text-wrap: pretty; }
.payg-page__terms :deep(.iconify) { flex: 0 0 auto; margin-top: .16rem; color: var(--text-faint); font-size: .9rem; }
.payg-page__grid--content > * { animation: payg-component 260ms cubic-bezier(.2, 0, 0, 1) both; animation-delay: var(--entry-delay, 0ms); }
.catalog-grid-swap-enter-active, .catalog-grid-swap-leave-active { transition: opacity 130ms ease-out, transform 130ms ease-out; }
.catalog-grid-swap-enter-from { opacity: 0; transform: translateY(4px); }
.catalog-grid-swap-leave-to { opacity: 0; transform: translateY(-4px); }
@media (min-width: 900px) { .payg-page__grid { gap: .85rem; } }
@keyframes payg-component { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
@media (prefers-reduced-motion: reduce) {
  .payg-page__grid--content > * { animation: payg-fade 120ms ease-out both; animation-delay: 0ms; }
  .catalog-grid-swap-enter-from, .catalog-grid-swap-leave-to { transform: none; }
}
@keyframes payg-fade { from { opacity: 0; } to { opacity: 1; } }
</style>
