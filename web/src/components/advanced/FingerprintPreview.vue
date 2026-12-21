<script setup lang="ts">
import { computed } from 'vue'
import { profileJA4T, type FingerprintNetwork, type FingerprintSpec } from './fingerprintProfiles'
import { useI18n } from '@/i18n'

const props = defineProps<{
  spec: FingerprintSpec
  network: FingerprintNetwork
}>()

const { t } = useI18n()
const ja4t = computed(() => profileJA4T(props.spec, props.network))
</script>

<template>
  <section class="fp-preview" :aria-label="t('advanced.fingerprint.previewTitle')">
    <header class="fp-preview-head">
      <h2>{{ t('advanced.fingerprint.previewTitle') }}</h2>
      <code class="fp-ja4t">{{ t('advanced.fingerprint.ja4tLabel') }}: {{ ja4t }}</code>
    </header>
    <div class="fp-opts" :aria-label="t('advanced.fingerprint.optionsLabel')">
      <code
        v-for="(opt, idx) in spec.options"
        :key="`${spec.id}-${idx}-${opt}`"
        class="fp-opt-chip"
        :data-kind="opt"
      >
        {{ opt }}
      </code>
    </div>
    <p class="fp-note">{{ t('advanced.fingerprint.xnuNote') }}</p>
  </section>
</template>

<style scoped>
.fp-preview { display: grid; gap: .5rem; padding: .8rem .95rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); }
.fp-preview-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .5rem; }
.fp-preview-head h2 { margin: 0; font-size: .82rem; font-weight: 600; color: var(--text-strong); }
.fp-ja4t { font-family: var(--font-mono); font-size: .72rem; color: var(--success, #90d4b2); background: color-mix(in srgb, var(--success, #90d4b2) 10%, var(--surface)); padding: .2rem .5rem; border-radius: 6px; border: 1px solid color-mix(in srgb, var(--success, #90d4b2) 28%, var(--line)); }
.fp-opts { display: flex; flex-wrap: wrap; gap: .35rem; }
.fp-opt-chip { font-family: var(--font-mono); font-size: .68rem; padding: .18rem .48rem; border-radius: 6px; border: 1px solid var(--line); background: var(--surface); color: var(--text-strong); }
.fp-opt-chip[data-kind='NOP'], .fp-opt-chip[data-kind='EOL'] { color: var(--text-faint); }
.fp-opt-chip[data-kind='MSS'], .fp-opt-chip[data-kind='WS'] { border-color: color-mix(in srgb, var(--accent) 42%, var(--line)); color: var(--accent); }
.fp-opt-chip[data-kind='TS'], .fp-opt-chip[data-kind='SACKP'] { border-color: color-mix(in srgb, var(--success, #90d4b2) 38%, var(--line)); color: var(--success, #90d4b2); }
.fp-note { margin: 0; font-size: .74rem; color: var(--text-muted); line-height: 1.45; }
@media (prefers-reduced-motion: no-preference) {
  .fp-preview { animation: fp-prev-in 220ms cubic-bezier(0.2, 0, 0, 1) both; }
}
@keyframes fp-prev-in { from { opacity: 0; transform: translate3d(0, 8px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
</style>
