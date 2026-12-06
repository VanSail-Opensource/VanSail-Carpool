<script setup lang="ts">
import { useI18n } from '@/i18n'

const { t } = useI18n()
</script>

<template>
  <section class="stablecoin-watch" role="status" aria-live="polite">
    <span class="stablecoin-watch__radar" aria-hidden="true">
      <i class="stablecoin-watch__ring stablecoin-watch__ring--one" />
      <i class="stablecoin-watch__ring stablecoin-watch__ring--two" />
      <span class="stablecoin-watch__core"><UIcon name="i-ph-broadcast" /></span>
    </span>
    <span class="stablecoin-watch__copy">
      <strong>{{ t('cryptoPayment.watchingTitle') }}</strong>
      <small>{{ t('cryptoPayment.watchingHint') }}</small>
    </span>
  </section>
</template>

<style scoped>
.stablecoin-watch { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; gap: .2rem .75rem; padding: .8rem .85rem; border: 1px solid color-mix(in srgb, var(--accent) 26%, var(--line)); border-radius: var(--radius-control); background: color-mix(in srgb, var(--accent-soft) 45%, var(--surface)); }
.stablecoin-watch__radar { position: relative; grid-row: 1 / 3; display: grid; place-items: center; width: 2.35rem; height: 2.35rem; flex: 0 0 auto; }
.stablecoin-watch__ring { position: absolute; inset: 0; border: 1px solid color-mix(in srgb, var(--accent) 50%, transparent); border-radius: 50%; opacity: 0; animation: stablecoin-watch-ping 2.8s var(--ease-out) infinite; }
.stablecoin-watch__ring--two { animation-delay: 1.4s; }
.stablecoin-watch__core { position: relative; display: grid; place-items: center; width: 1.5rem; height: 1.5rem; border-radius: 50%; color: var(--accent-strong); background: color-mix(in srgb, var(--accent) 16%, transparent); font-size: .95rem; }
.stablecoin-watch__copy { display: grid; gap: .18rem; min-width: 0; }
.stablecoin-watch__copy strong { font-size: .78rem; font-weight: 600; }
.stablecoin-watch__copy small { color: var(--text-muted); font-size: .7rem; line-height: 1.45; }
@keyframes stablecoin-watch-ping {
  0% { opacity: 0; transform: scale(.45); }
  22% { opacity: .75; }
  100% { opacity: 0; transform: scale(1.2); }
}
@media (prefers-reduced-motion: reduce) {
  .stablecoin-watch__ring { animation: none; opacity: .3; }
  .stablecoin-watch__ring--two { display: none; }
}
</style>
