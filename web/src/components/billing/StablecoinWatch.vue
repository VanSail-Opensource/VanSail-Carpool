<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'

const props = defineProps<{ cancelling?: boolean }>()

const { t } = useI18n()
const steps = computed(() => [
  { key: 'awaiting', label: t('cryptoPayment.watchSteps.awaiting'), active: !props.cancelling },
  { key: 'confirming', label: t('cryptoPayment.watchSteps.confirming'), active: false },
  { key: 'credited', label: t('cryptoPayment.watchSteps.credited'), active: false },
])
</script>

<template>
  <section class="stablecoin-watch" :class="{ 'stablecoin-watch--cancelling': cancelling }" role="status" aria-live="polite">
    <div class="stablecoin-watch__head">
      <span class="stablecoin-watch__radar" aria-hidden="true">
        <i v-if="!cancelling" class="stablecoin-watch__ring" />
        <span class="stablecoin-watch__core">
          <UIcon :name="cancelling ? 'i-ph-arrows-clockwise' : 'i-ph-broadcast'" :class="{ 'icon-spin': cancelling }" />
        </span>
      </span>
      <span class="stablecoin-watch__copy">
        <strong>{{ cancelling ? t('payment.cancelling') : t('cryptoPayment.watchingTitle') }}</strong>
        <small v-if="!cancelling">{{ t('cryptoPayment.watchingHint') }}</small>
      </span>
    </div>
    <ol v-if="!cancelling" class="stablecoin-watch__rail">
      <li v-for="step in steps" :key="step.key" class="stablecoin-watch__step" :class="{ 'stablecoin-watch__step--active': step.active }">
        <span class="stablecoin-watch__dot" aria-hidden="true" />
        <span>{{ step.label }}</span>
      </li>
    </ol>
  </section>
</template>

<style scoped>
.stablecoin-watch { display: grid; gap: .65rem; padding: .85rem .95rem; border: 1px solid color-mix(in srgb, var(--accent) 28%, var(--line)); border-radius: var(--radius-control); background: color-mix(in srgb, var(--accent-soft) 42%, var(--surface)); transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.stablecoin-watch--cancelling { border-color: var(--line); background: var(--surface-raised); }
.stablecoin-watch__head { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; gap: .75rem; }
.stablecoin-watch__radar { position: relative; display: grid; place-items: center; width: 2.35rem; height: 2.35rem; flex: 0 0 auto; }
.stablecoin-watch__ring { position: absolute; inset: 0; border: 1px solid color-mix(in srgb, var(--accent) 48%, transparent); border-radius: 50%; opacity: 0; animation: stablecoin-watch-ping 2.8s var(--ease-out) infinite; }
.stablecoin-watch__core { position: relative; display: grid; place-items: center; width: 1.55rem; height: 1.55rem; border-radius: 50%; color: var(--accent-strong); background: color-mix(in srgb, var(--accent) 16%, transparent); font-size: .95rem; }
.stablecoin-watch--cancelling .stablecoin-watch__core { color: var(--text-muted); background: color-mix(in srgb, var(--line) 45%, transparent); }
.stablecoin-watch__copy { display: grid; gap: .16rem; min-width: 0; }
.stablecoin-watch__copy strong { font-size: .82rem; font-weight: 600; color: var(--text-strong); }
.stablecoin-watch__copy small { color: var(--text-muted); font-size: .75rem; line-height: 1.45; }
.stablecoin-watch__rail { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: .4rem; list-style: none; margin: 0; padding: .55rem 0 0; border-top: 1px solid color-mix(in srgb, var(--accent) 16%, var(--line)); }
.stablecoin-watch__step { display: inline-flex; align-items: center; gap: .32rem; min-width: 0; color: var(--text-faint); font-size: .75rem; }
.stablecoin-watch__step--active { color: var(--accent-strong); font-weight: 600; }
.stablecoin-watch__dot { width: .4rem; height: .4rem; border-radius: 999px; flex: none; background: var(--line-strong); }
.stablecoin-watch__step--active .stablecoin-watch__dot { background: var(--accent); }
@keyframes stablecoin-watch-ping {
  0% { opacity: 0; transform: scale(.48); }
  25% { opacity: .72; }
  100% { opacity: 0; transform: scale(1.2); }
}
@media (prefers-reduced-motion: reduce) {
  .stablecoin-watch__ring { animation: none; opacity: .32; }
}
</style>
