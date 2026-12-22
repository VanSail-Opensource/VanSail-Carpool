<script setup lang="ts">
import { computed } from 'vue'
import {
  ADAPTIVE_MIRROR_FIELDS,
  profileJA4T,
  profileMSS,
  type FingerprintNetwork,
  type FingerprintSpec,
} from './fingerprintProfiles'
import { useI18n } from '@/i18n'

const props = defineProps<{
  spec: FingerprintSpec | null
  network: FingerprintNetwork
  isAdaptive?: boolean
}>()

const { t } = useI18n()

const mss = computed(() => profileMSS(props.network))
const ja4t = computed(() => (props.spec ? profileJA4T(props.spec, props.network) : null))
const mssSummary = computed(() => {
  if (!mss.value) return t('advanced.fingerprint.network.passthrough.desc')
  return `${mss.value.v4} (IPv4) / ${mss.value.v6} (IPv6)`
})
const staticNoteKey = computed(() =>
  props.spec?.id === 'apple' ? 'advanced.fingerprint.xnuNote' : 'advanced.fingerprint.staticNote',
)
</script>

<template>
  <section
    v-if="isAdaptive"
    class="fp-preview fp-preview--adaptive"
    :aria-label="t('advanced.fingerprint.adaptivePreviewTitle')"
  >
    <header class="fp-preview-head">
      <h2>{{ t('advanced.fingerprint.adaptivePreviewTitle') }}</h2>
      <span class="fp-mirror-badge">
        <span class="fp-live-dot" aria-hidden="true" />
        {{ t('advanced.fingerprint.mirrorBadge') }}
      </span>
    </header>
    <div class="fp-mss-strip">
      <span class="fp-kv-label">{{ t('advanced.fingerprint.adaptiveMssLabel') }}</span>
      <code class="fp-kv-val">{{ mssSummary }}</code>
    </div>
    <ul class="fp-mirror-grid" :aria-label="t('advanced.fingerprint.adaptivePreviewTitle')">
      <li v-for="field in ADAPTIVE_MIRROR_FIELDS" :key="field" class="fp-mirror-item">
        <UIcon name="i-ph-check-circle" class="size-3.5 shrink-0 fp-mirror-check" aria-hidden="true" />
        <span>{{ t(`advanced.fingerprint.mirrorFields.${field}`) }}</span>
      </li>
    </ul>
    <p class="fp-note">{{ t('advanced.fingerprint.adaptiveFallbackNote') }}</p>
  </section>

  <section v-else-if="spec" class="fp-preview" :aria-label="t('advanced.fingerprint.previewTitle')">
    <header class="fp-preview-head">
      <h2>{{ t('advanced.fingerprint.previewTitle') }}</h2>
      <code class="fp-ja4t">{{ t('advanced.fingerprint.ja4tLabel') }}: {{ ja4t }}</code>
    </header>
    <dl class="fp-stat-row">
      <div><dt>{{ t('advanced.fingerprint.staticSpecs.ttl') }}</dt><dd>{{ spec.ttl }}</dd></div>
      <div><dt>{{ t('advanced.fingerprint.staticSpecs.win') }}</dt><dd>{{ spec.winV4 }}</dd></div>
      <div><dt>{{ t('advanced.fingerprint.staticSpecs.mss') }}</dt><dd>{{ mss ? `${mss.v4} / ${mss.v6}` : '—' }}</dd></div>
      <div><dt>{{ t('advanced.fingerprint.staticSpecs.wscale') }}</dt><dd>{{ spec.wscale }}</dd></div>
      <div><dt>{{ t('advanced.fingerprint.staticSpecs.ports') }}</dt><dd>{{ spec.ephemeralRange }}</dd></div>
    </dl>
    <div class="fp-opts-block">
      <span class="fp-kv-label">{{ t('advanced.fingerprint.optionsLabel') }}</span>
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
    </div>
    <p class="fp-note">{{ t(staticNoteKey) }}</p>
  </section>
</template>

<style scoped>
.fp-preview { display: grid; gap: .7rem; padding: .9rem 1rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); min-width: 0; }
.fp-preview--adaptive { border-color: color-mix(in srgb, var(--success, #90d4b2) 32%, var(--line)); background: linear-gradient(160deg, color-mix(in srgb, var(--success, #90d4b2) 6%, var(--surface-raised)), var(--surface-raised) 65%); }
.fp-preview-head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .5rem; }
.fp-preview-head h2 { margin: 0; font-size: .84rem; font-weight: 600; color: var(--text-strong); }
.fp-ja4t, .fp-mirror-badge { display: inline-flex; align-items: center; gap: .38rem; font-family: var(--font-mono); font-size: .71rem; color: var(--success, #90d4b2); background: color-mix(in srgb, var(--success, #90d4b2) 10%, var(--surface)); padding: .22rem .52rem; border-radius: 7px; border: 1px solid color-mix(in srgb, var(--success, #90d4b2) 28%, var(--line)); font-variant-numeric: tabular-nums; max-width: 100%; overflow-wrap: anywhere; }
.fp-live-dot { width: .42rem; height: .42rem; border-radius: 999px; background: var(--success, #90d4b2); flex-shrink: 0; }
.fp-mss-strip { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .35rem .75rem; padding: .5rem .7rem; border-radius: 9px; border: 1px solid var(--line); background: color-mix(in srgb, var(--canvas) 55%, var(--surface)); }
.fp-kv-label { font-size: .72rem; color: var(--text-muted); }
.fp-kv-val { font-family: var(--font-mono); font-size: .73rem; color: var(--text-strong); font-variant-numeric: tabular-nums; }
.fp-mirror-grid { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: .42rem; }
.fp-mirror-item { display: flex; align-items: center; gap: .38rem; padding: .38rem .52rem; border-radius: 8px; border: 1px solid var(--line); background: color-mix(in srgb, var(--surface) 78%, transparent); font-size: .72rem; color: var(--text-strong); min-width: 0; }
.fp-mirror-item span { min-width: 0; overflow-wrap: anywhere; }
.fp-mirror-check { color: var(--success, #90d4b2); }
.fp-stat-row { margin: 0; display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: .45rem; }
.fp-stat-row > div { display: grid; gap: .12rem; padding: .42rem .56rem; border-radius: 9px; border: 1px solid var(--line); background: color-mix(in srgb, var(--canvas) 50%, var(--surface)); min-width: 0; }
.fp-stat-row dt { font-size: .66rem; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.04em; }
.fp-stat-row dd { margin: 0; font-family: var(--font-mono); font-size: .75rem; color: var(--text-strong); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.fp-opts-block { display: grid; gap: .35rem; }
.fp-opts { display: flex; flex-wrap: wrap; gap: .32rem; }
.fp-opt-chip { font-family: var(--font-mono); font-size: .68rem; padding: .18rem .46rem; border-radius: 6px; border: 1px solid var(--line); background: var(--surface); color: var(--text-strong); }
.fp-opt-chip[data-kind='NOP'], .fp-opt-chip[data-kind='EOL'] { color: var(--text-faint); }
.fp-opt-chip[data-kind='MSS'], .fp-opt-chip[data-kind='WS'] { border-color: color-mix(in srgb, var(--accent) 42%, var(--line)); color: var(--accent); }
.fp-opt-chip[data-kind='TS'], .fp-opt-chip[data-kind='SACKP'] { border-color: color-mix(in srgb, var(--success, #90d4b2) 38%, var(--line)); color: var(--success, #90d4b2); }
.fp-note { margin: 0; font-size: .74rem; color: var(--text-muted); line-height: 1.5; }
@media (max-width: 680px) {
  .fp-mirror-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .fp-stat-row { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 420px) {
  .fp-stat-row { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (prefers-reduced-motion: no-preference) {
  .fp-preview { animation: fp-prev-in 220ms cubic-bezier(0.2, 0, 0, 1) both; }
  .fp-live-dot { animation: fp-live-pulse 2.2s ease-in-out infinite; }
}
@keyframes fp-prev-in { from { opacity: 0; transform: translate3d(0, 8px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
@keyframes fp-live-pulse { 0%, 100% { opacity: 1; transform: scale(1); } 50% { opacity: 0.55; transform: scale(1.22); } }
</style>
