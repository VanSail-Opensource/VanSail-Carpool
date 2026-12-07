<script setup lang="ts">
import { useI18n } from '@/i18n'

defineEmits<{ addBalance: [] }>()
const { t } = useI18n()
const billingModes = [
  { icon: 'i-ph-gauge', title: 'dashboard.billingTrafficTitle', copy: 'dashboard.billingTrafficCopy', advantage: 'dashboard.billingTrafficAdvantage' },
  { icon: 'i-ph-clock-countdown', title: 'dashboard.billingHourlyTitle', copy: 'dashboard.billingHourlyCopy', advantage: 'dashboard.billingHourlyAdvantage' },
] as const
</script>

<template>
  <section class="section-block add-balance" data-add-balance-guide>
    <div class="add-balance__art" aria-hidden="true">
      <span class="add-balance__glow" />
      <span class="add-balance__ring" />
      <span class="add-balance__wallet"><UIcon name="i-ph-wallet-duotone" /></span>
      <span class="add-balance__coin add-balance__coin--one"><UIcon name="i-ph-coin-duotone" /></span>
      <span class="add-balance__coin add-balance__coin--two"><UIcon name="i-ph-coin-duotone" /></span>
    </div>
    <h2>{{ t('dashboard.addBalanceTitle') }}</h2>
    <UButton color="primary" variant="solid" icon="i-ph-plus-bold" :label="t('billing.addBalance')" data-haptic="open" @click="$emit('addBalance')" />
    <ul class="add-balance__billing">
      <li
        v-for="(mode, index) in billingModes"
        :key="mode.title"
        class="add-balance__billing-row"
        :style="{ animationDelay: `${160 + index * 140}ms` }"
      >
        <span class="add-balance__billing-mark" aria-hidden="true">
          <span class="add-balance__billing-ring" />
          <UIcon :name="mode.icon" class="add-balance__billing-icon" />
        </span>
        <span class="add-balance__billing-copy">
          <strong>{{ t(mode.title) }}</strong>
          <small>{{ t(mode.copy) }}</small>
          <em class="add-balance__billing-advantage">
            <UIcon name="i-ph-check-circle" aria-hidden="true" />
            {{ t(mode.advantage) }}
          </em>
        </span>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.add-balance { display: grid; justify-items: center; gap: .65rem; padding-block: 2rem; overflow: hidden; text-align: center; }
.add-balance h2 { margin: 0; font-size: 1.05rem; font-weight: 650; animation: add-balance-rise 420ms ease-out both; }
.add-balance :deep(button) { animation: add-balance-rise 420ms ease-out 70ms both; }
.add-balance__art { position: relative; display: grid; place-items: center; width: 7rem; height: 5rem; margin-bottom: .1rem; animation: add-balance-rise 420ms ease-out both; }
.add-balance__glow { position: absolute; inset: .15rem; border-radius: 50%; background: radial-gradient(circle, color-mix(in srgb, var(--accent) 24%, transparent), transparent 70%); opacity: .8; }
.add-balance__ring { position: absolute; width: 4.4rem; height: 4.4rem; border: 1px solid color-mix(in srgb, var(--accent) 34%, transparent); border-radius: 50%; }
.add-balance__wallet { position: relative; color: var(--accent); font-size: 2.35rem; }
.add-balance__coin { position: absolute; color: var(--warning); font-size: 1.15rem; opacity: .88; }
.add-balance__coin--one { top: .1rem; right: 1.1rem; }
.add-balance__coin--two { bottom: .25rem; left: .95rem; }
.add-balance__billing { display: grid; gap: .6rem; width: 100%; max-width: 25rem; margin: .45rem 0 0; padding: 0; list-style: none; text-align: left; }
.add-balance__billing-row { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: start; gap: .6rem; animation: add-balance-reveal 360ms cubic-bezier(.23, 1, .32, 1) both; }
.add-balance__billing-mark { position: relative; display: grid; place-items: center; width: 2rem; height: 2rem; margin-top: .05rem; color: var(--accent); }
.add-balance__billing-ring { position: absolute; inset: 0; border: 1px solid color-mix(in srgb, var(--accent) 38%, transparent); border-radius: 50%; }
.add-balance__billing-icon { position: relative; font-size: 1.05rem; }
.add-balance__billing-row strong { display: block; font-size: .85rem; font-weight: 600; }
.add-balance__billing-row small { display: block; margin-top: .15rem; color: var(--text-muted); font-size: .78rem; line-height: 1.45; }
.add-balance__billing-advantage { display: inline-flex; align-items: center; gap: .3rem; margin-top: .3rem; color: var(--success); font-size: .75rem; font-style: normal; font-weight: 600; line-height: 1.35; }
.add-balance__billing-advantage :deep(svg) { flex: none; }
@keyframes add-balance-rise { from { opacity: 0; transform: translateY(5px); } to { opacity: 1; transform: translateY(0); } }
@keyframes add-balance-reveal { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
@media (prefers-reduced-motion: reduce) {
  .add-balance__art, .add-balance h2, .add-balance :deep(button), .add-balance__billing-row { animation: none; }
}
</style>
