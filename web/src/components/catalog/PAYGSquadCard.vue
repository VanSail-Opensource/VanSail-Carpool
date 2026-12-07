<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import LivePrice from '@/components/common/LivePrice.vue'
import type { PAYGSquad } from '@/api/payg'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'
import { formatMemberMoney } from '@/utils/displayCurrency'
import SquadPricingCard from './SquadPricingCard.vue'
import PAYGStatusDot from './PAYGStatusDot.vue'

const props = withDefaults(defineProps<{ item: PAYGSquad; shareRatio?: number | null }>(), { shareRatio: null })
const { t } = useI18n()
const trafficDelta = shallowRef<string | null>(null)
let deltaTimer: ReturnType<typeof globalThis.setTimeout> | undefined
const sharePercent = computed(() => props.shareRatio !== null && props.shareRatio > 0 ? Math.max(1, Math.round(props.shareRatio * 100)) : 0)
const statusModifier = computed(() => {
  if (props.item.status === 'unavailable' || props.item.status === 'disabled') return 'payg-squad--muted'
  if (props.item.status === 'insufficient_balance') return 'payg-squad--warning'
  return ''
})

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
  <SquadPricingCard class="payg-squad" :class="statusModifier" :squad="item.squad" :selected="false" :included="false" informational>
    <template #status><PAYGStatusDot :status="item.status" /></template>
    <template #price>
      <span class="payg-squad__price">
        <strong :key="item.squad.paygPrice?.minor ?? item.squad.price.minor" class="payg-squad__value">{{ formatMemberMoney(item.squad.paygPrice ?? item.squad.price) }}</strong>
        <small>{{ t('payg.perGB') }}</small>
        <LivePrice :decision="item.squad.pricingDecision" />
      </span>
    </template>
    <footer class="payg-squad__footer">
      <div
        v-if="sharePercent > 0"
        class="payg-squad__share"
        :title="t('payg.shareLabel', { percent: sharePercent })"
        :aria-label="t('payg.shareLabel', { percent: sharePercent })"
      >
        <i :style="{ transform: `scaleX(${shareRatio ?? 0})` }" />
      </div>
      <div class="payg-squad__usage">
        <div class="payg-squad__stat">
          <span class="payg-squad__stat-label">
            <UIcon name="i-ph-arrows-down-up" :class="{ 'payg-squad__flow--active': trafficDelta }" aria-hidden="true" />
            <span>{{ t('payg.traffic') }}</span>
          </span>
          <span class="payg-squad__stat-value">
            <strong :key="item.trafficBytes" class="payg-squad__value">{{ formatBytes(item.trafficBytes) }}</strong>
            <Transition name="payg-delta">
              <span v-if="trafficDelta" class="payg-squad__delta" :aria-label="t('payg.trafficAdded', { value: trafficDelta })"><UIcon name="i-ph-arrow-up-bold" aria-hidden="true" />{{ trafficDelta }}</span>
            </Transition>
          </span>
        </div>
        <div class="payg-squad__stat payg-squad__stat--end">
          <span class="payg-squad__stat-label">
            <UIcon name="i-ph-coins" aria-hidden="true" />
            <span>{{ t('payg.spent') }}</span>
          </span>
          <strong :key="item.spent.minor" class="payg-squad__value">{{ formatMemberMoney(item.spent) }}</strong>
        </div>
      </div>
    </footer>
  </SquadPricingCard>
</template>

<style scoped>
.payg-squad { display: flex; flex-direction: column; }
.payg-squad--muted { opacity: .8; }
.payg-squad--warning { border-color: color-mix(in srgb, var(--warning) 36%, var(--line)); }
.payg-squad :deep(.squad-profile-summary__name-tags) { margin-inline-start: -.15rem; }
.payg-squad__price { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: flex-end; gap: .15rem .24rem; }
.payg-squad__price strong { font: 650 1.24rem var(--font-mono); letter-spacing: -.025em; color: var(--text-strong); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.payg-squad__price :deep(.live-price) { flex-basis: 100%; justify-content: flex-end; }
.payg-squad__price small { color: var(--text-muted); font-size: .76rem; white-space: nowrap; }
.payg-squad__footer {
  position: relative;
  overflow: hidden;
  border-radius: var(--radius-inner, 12px);
  background: var(--canvas-soft);
  border: 1px solid color-mix(in srgb, var(--line) 78%, transparent);
}
.payg-squad__share { height: 2px; width: 100%; background: color-mix(in srgb, var(--line) 60%, transparent); }
.payg-squad__share > i { display: block; width: 100%; height: 100%; background: var(--squad-profile-tone, var(--accent)); transform-origin: left; transition: transform 280ms cubic-bezier(.2, 0, 0, 1); }
.payg-squad__usage { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
.payg-squad__stat { display: grid; gap: .2rem; min-width: 0; padding: .55rem .7rem; }
.payg-squad__stat + .payg-squad__stat { border-inline-start: 1px solid color-mix(in srgb, var(--line) 68%, transparent); }
.payg-squad__stat-label { display: inline-flex; align-items: center; gap: .28rem; color: var(--text-muted); font-size: .75rem; line-height: 1.3; }
.payg-squad__stat-label :deep(.iconify) { flex: none; color: var(--text-faint); font-size: .88rem; }
.payg-squad__stat-value { display: flex; flex-wrap: wrap; align-items: center; gap: .32rem; min-width: 0; }
.payg-squad__value { font: 600 .88rem var(--font-mono); color: var(--text-strong); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; animation: payg-value-tick 260ms cubic-bezier(.2, 0, 0, 1); }
.payg-squad__flow--active { color: var(--accent) !important; animation: payg-flow-pulse 900ms ease-out 2; }
.payg-squad__delta { display: inline-flex; align-items: center; gap: .08rem; padding: .08rem .38rem; border-radius: 999px; color: var(--accent-strong); background: var(--accent-soft); font: 650 .75rem var(--font-mono); white-space: nowrap; }
.payg-squad__delta :deep(.iconify) { font-size: .68rem; }
.payg-delta-enter-active, .payg-delta-leave-active { transition: opacity 200ms cubic-bezier(.2, 0, 0, 1), transform 220ms cubic-bezier(.2, 0, 0, 1); }
.payg-delta-enter-from, .payg-delta-leave-to { opacity: 0; transform: translateY(3px) scale(.94); }
@keyframes payg-value-tick { from { opacity: .55; transform: translateY(3px); } to { opacity: 1; transform: none; } }
@keyframes payg-flow-pulse { 0%, 100% { opacity: .65; } 50% { opacity: 1; transform: translateY(-1px); } }
@media (prefers-reduced-motion: reduce) {
  .payg-squad__value, .payg-squad__flow--active { animation: none; }
  .payg-squad__share > i, .payg-delta-enter-active, .payg-delta-leave-active { transition: none; }
}
</style>
