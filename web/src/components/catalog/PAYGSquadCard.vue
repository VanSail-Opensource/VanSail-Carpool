<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import LivePrice from '@/components/common/LivePrice.vue'
import type { PAYGSquad } from '@/api/payg'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { formatMemberMoney } from '@/utils/displayCurrency'
import SquadPricingCard from './SquadPricingCard.vue'
import PAYGStatusDot from './PAYGStatusDot.vue'

const props = defineProps<{ item: PAYGSquad; share?: number }>()
const { t } = useI18n()
const trafficDelta = shallowRef<string | null>(null)
let deltaTimer: ReturnType<typeof globalThis.setTimeout> | undefined
const shareRatio = computed(() => Math.min(1, Math.max(0, props.share ?? 0)))
const sharePercent = computed(() => Math.round(shareRatio.value * 100))
const shareLabel = computed(() => sharePercent.value < 1
  ? t('payg.shareBelowOne')
  : t('payg.shareOfTraffic', { percent: sharePercent.value }))

// Only a positive increase is worth a change cue; a lower 72-hour window after
// expiry is not a value moment and would make the card feel noisy.
watch(() => props.item.trafficBytes, (next, previous) => {
  if (!previous) return
  try {
    const delta = BigInt(next) - BigInt(previous)
    if (delta <= 0n) return
    trafficDelta.value = `+${formatBytes(delta.toString())}`
    if (deltaTimer !== undefined) globalThis.clearTimeout(deltaTimer)
    deltaTimer = globalThis.setTimeout(() => { trafficDelta.value = null }, 3200)
  } catch {
    // Malformed historical values keep the previous display untouched.
  }
})
onScopeDispose(() => { if (deltaTimer !== undefined) globalThis.clearTimeout(deltaTimer) })
</script>

<template>
  <SquadPricingCard class="payg-squad" :squad="item.squad" :selected="false" :included="false" informational>
    <template #status><PAYGStatusDot :status="item.status" /></template>
    <template #price><span class="payg-squad__price"><strong :key="item.squad.paygPrice?.minor ?? item.squad.price.minor" class="payg-squad__value">{{ formatMemberMoney(item.squad.paygPrice ?? item.squad.price) }}</strong><small>{{ t('payg.perGB') }}</small><LivePrice :decision="item.squad.pricingDecision" /></span></template>
    <footer class="payg-squad__footer">
      <div class="payg-squad__usage">
        <span class="payg-squad__stat">
          <UIcon name="i-ph-arrows-down-up" :class="{ 'payg-squad__flow--active': trafficDelta }" aria-hidden="true" />
          <span class="sr-only">{{ t('payg.traffic') }} </span>
          <strong :key="item.trafficBytes" class="payg-squad__value">{{ formatBytes(item.trafficBytes) }}</strong>
          <Transition name="payg-delta">
            <span v-if="trafficDelta" class="payg-squad__delta" :aria-label="t('payg.trafficAdded', { value: trafficDelta })"><UIcon name="i-ph-arrow-up-bold" aria-hidden="true" />{{ trafficDelta }}</span>
          </Transition>
        </span>
        <span class="payg-squad__stat">
          <UIcon name="i-ph-coins" aria-hidden="true" />
          <span class="sr-only">{{ t('payg.spent') }} </span>
          <strong :key="item.spent.minor" class="payg-squad__value">{{ formatMemberMoney(item.spent) }}</strong>
        </span>
      </div>
      <div v-if="shareRatio > 0" class="payg-squad__share">
        <span class="payg-squad__share-track" aria-hidden="true"><span :style="{ transform: `scaleX(${shareRatio})` }" /></span>
        <small>{{ shareLabel }}</small>
      </div>
    </footer>
  </SquadPricingCard>
</template>

<style scoped>
.payg-squad { display: flex; flex-direction: column; }
.payg-squad :deep(.squad-profile-summary__name-tags) { margin-inline-start: -.2rem; }
.payg-squad__price { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: flex-end; gap: .15rem .2rem; }
.payg-squad__price strong { font: 600 1.05rem var(--font-mono); overflow-wrap: anywhere; }
.payg-squad__price :deep(.live-price) { flex-basis: 100%; justify-content: flex-end; }
.payg-squad__price small { color: var(--text-muted); font-size: .65rem; white-space: nowrap; }
.payg-squad__footer { display: flex; flex-wrap: wrap; align-items: center; gap: .45rem .6rem; }
.payg-squad__usage { display: flex; width: 100%; justify-content: space-between; flex-wrap: wrap; gap: .65rem; font: .73rem var(--font-mono); color: var(--text-muted); }
.payg-squad__stat { display: inline-flex; align-items: center; gap: .25rem; min-width: 0; }
.payg-squad__stat > :deep(.iconify) { flex: 0 0 auto; color: var(--text-faint); font-size: .85rem; }
.payg-squad__value { font-weight: 600; animation: payg-value-tick 420ms var(--ease-out); }
.payg-squad__flow--active { color: var(--accent) !important; animation: payg-flow-pulse 1s ease-out 2; }
.payg-squad__delta { display: inline-flex; align-items: center; gap: .08rem; padding: .04rem .28rem; border-radius: 999px; color: var(--accent); background: var(--accent-soft); font: 650 .62rem var(--font-mono); white-space: nowrap; }
.payg-squad__delta :deep(.iconify) { font-size: .68rem; }
.payg-squad__share { display: grid; gap: .2rem; width: 100%; margin-top: .1rem; }
.payg-squad__share-track { height: .22rem; overflow: hidden; border-radius: 999px; background: var(--line); }
.payg-squad__share-track > span { display: block; width: 100%; height: 100%; border-radius: inherit; background: color-mix(in srgb, var(--accent) 72%, var(--line)); transform-origin: left; transition: transform .55s var(--ease-out); }
.payg-squad__share small { color: var(--text-faint); font-size: .62rem; line-height: 1.3; }
.payg-delta-enter-active, .payg-delta-leave-active { transition: opacity .22s var(--ease-out), transform .22s var(--ease-out); }
.payg-delta-enter-from, .payg-delta-leave-to { opacity: 0; transform: translateY(2px); }
@keyframes payg-value-tick { from { opacity: .55; transform: translateY(2px); } to { opacity: 1; transform: none; } }
@keyframes payg-flow-pulse { 0%, 100% { opacity: .6; } 50% { opacity: 1; transform: translateY(-1px); } }
@media (prefers-reduced-motion: reduce) {
  .payg-squad__value, .payg-squad__flow--active { animation: none; }
  .payg-squad__share-track > span, .payg-delta-enter-active, .payg-delta-leave-active { transition: none; }
}
</style>
