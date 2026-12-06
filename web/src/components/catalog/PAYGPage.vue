<script setup lang="ts">
import { computed, watch } from 'vue'
import { paygApi } from '@/api/payg'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { useSubscriptionData } from '@/components/subscription/useSubscriptionData'
import { useI18n } from '@/i18n'
import { usePreferencesStore } from '@/stores/preferences'
import type { PAYGSquad } from '@/api/payg'
import PAYGSquadCard from './PAYGSquadCard.vue'
import PAYGSummary from './PAYGSummary.vue'

const { t } = useI18n()
const preferences = usePreferencesStore()
const { value: data, loading, error, refresh } = useSubscriptionData(paygApi.get, 15_000, 'payg.loadFailed', undefined, '/api/v1/payg')
const squads = computed(() => data.value?.squads.filter(item => item.squad.paygState !== 'hidden') ?? [])
const visibleTraffic = computed(() => squads.value.reduce((total, item) => {
  try {
    return total + BigInt(item.trafficBytes)
  } catch {
    return total
  }
}, 0n))
function trafficShare(item: PAYGSquad): number {
  if (visibleTraffic.value <= 0n) return 0
  try {
    return Number(BigInt(item.trafficBytes) * 1000n / visibleTraffic.value) / 1000
  } catch {
    return 0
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
      <UButton color="neutral" variant="outline" :label="t('common.tryAgain')" data-haptic="retry" @click="refresh()" />
    </div>
    <div v-if="loading" class="payg-page__grid"><span class="sr-only" role="status">{{ $t('common.loading') }}</span><SkeletonBlock v-for="index in 3" :key="index" height="9rem" /></div>
    <template v-else-if="data">
      <p v-if="!squads.length" class="payg-page__empty">{{ t('payg.empty') }}</p>
      <template v-else>
        <PAYGSummary :traffic-bytes="data.trafficBytes" :spent="data.spent" :balance="data.balance" :squad-count="squads.length" />
        <div class="payg-page__grid payg-page__grid--content">
          <PAYGSquadCard v-for="(item, index) in squads" :key="item.squad.id" :item="item" :share="trafficShare(item)" :style="{ '--entry-delay': `${Math.min(index, 5) * 30}ms` }" />
        </div>
      </template>
    </template>
  </section>
</template>

<style scoped>
.payg-page { display: grid; gap: .6rem; }
.payg-page__grid { display: grid; gap: .65rem; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); align-items: stretch; }
.payg-page__empty { margin: 0; padding-block: 1.5rem; text-align: center; color: var(--text-muted); font-size: .8rem; }
.payg-page__error { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .5rem; }
.payg-page__grid--content > * { animation: payg-component 220ms ease-out both; animation-delay: var(--entry-delay, 0ms); }
@media (min-width: 900px) { .payg-page__grid { gap: .8rem; } }
@keyframes payg-component { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: translateY(0); } }
@media (prefers-reduced-motion: reduce) { .payg-page__grid > * { animation: none; } }
</style>
