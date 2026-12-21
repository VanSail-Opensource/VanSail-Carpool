<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { Motion } from 'motion-v'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import FingerprintNetworkSwitch from '@/components/advanced/FingerprintNetworkSwitch.vue'
import FingerprintPreview from '@/components/advanced/FingerprintPreview.vue'
import {
  FINGERPRINT_OS_SPECS,
  composeFingerprintProfile,
  profileMSS,
  splitFingerprintProfile,
  type FingerprintNetwork,
  type FingerprintOS,
} from '@/components/advanced/fingerprintProfiles'
import NetworkHeroScene from '@/components/advanced/NetworkHeroScene.vue'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

const { t } = useI18n()
const state = shallowRef<AdvancedFeatureState | null>(null)
const selectedOs = shallowRef<FingerprintOS>('off')
const selectedNet = shallowRef<FingerprintNetwork>('normal')
const loading = shallowRef(true)
const saving = shallowRef(false)
const error = shallowRef<string | null>(null)
const saved = shallowRef(false)

const composed = computed(() => composeFingerprintProfile(selectedOs.value, selectedNet.value))
const activeSpec = computed(() => FINGERPRINT_OS_SPECS.find(item => item.id === selectedOs.value) ?? null)
const mss = computed(() => profileMSS(selectedNet.value))
const dirty = computed(() => Boolean(state.value && composed.value !== state.value.fingerprintProfile))
const badgeLabel = computed(() => {
  const osTitle = t(`advanced.fingerprint.profiles.${selectedOs.value}.title`)
  if (selectedOs.value === 'off') return osTitle
  return `${osTitle} · ${t(`advanced.fingerprint.network.${selectedNet.value}.title`)}`
})

function selectOs(os: FingerprintOS): void {
  selectedOs.value = os
  saved.value = false
}

function selectNet(net: FingerprintNetwork): void {
  selectedNet.value = net
  saved.value = false
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const value = await advancedApi.status()
    state.value = value
    const parsed = splitFingerprintProfile(value.fingerprintProfile)
    selectedOs.value = parsed.os
    selectedNet.value = parsed.network
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (!state.value || saving.value) return
  saving.value = true
  error.value = null
  saved.value = false
  try {
    state.value = await advancedApi.updateNetwork(composed.value, state.value.eimNatEnabled)
    const parsed = splitFingerprintProfile(state.value.fingerprintProfile)
    selectedOs.value = parsed.os
    selectedNet.value = parsed.network
    saved.value = true
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    saving.value = false
  }
}

onMounted(() => void load())
</script>

<template>
  <div class="page fp-page">
    <AdvancedFeatureHero :tone="selectedOs === 'off' ? 'accent' : 'success'">
      <template #badge>
        <UBadge :color="selectedOs === 'off' ? 'neutral' : 'success'" variant="subtle">{{ badgeLabel }}</UBadge>
      </template>
      <template #title><h1>{{ t('advanced.fingerprint.title') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.fingerprint.uniformNotice') }}</p></template>
      <template v-if="state" #meta>
        <p class="text-xs font-mono">{{ t('advanced.fingerprint.coverage', { capable: state.fingerprintCapableNodes, total: state.totalNodes }) }}</p>
      </template>
      <template #visual><NetworkHeroScene scene="fingerprint" :profile="composed" :cellular="selectedNet === 'cellular'" /></template>
    </AdvancedFeatureHero>

    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />
    <template v-else-if="state">
      <div class="fp-os-section" role="radiogroup" :aria-label="t('advanced.fingerprint.osGroup')">
        <h2 class="fp-section-label">{{ t('advanced.fingerprint.osGroup') }}</h2>
        <UButton
          color="neutral"
          variant="soft"
          class="fp-card fp-card--off"
          :ui="{ base: 'w-full justify-between items-center text-start whitespace-normal h-auto px-4 py-3 rounded-2xl' }"
          :data-selected="selectedOs === 'off'"
          :aria-checked="selectedOs === 'off'"
          role="radio"
          @click="selectOs('off')"
        >
          <Motion v-if="selectedOs === 'off'" as="span" layout-id="fp-os-ring" class="fp-active-ring" :transition="{ type: 'spring', duration: 0.34, bounce: 0 }" aria-hidden="true" />
          <div class="fp-off-left">
            <span class="fp-icon"><UIcon name="i-ph-minus-circle" aria-hidden="true" /></span>
            <div class="fp-off-copy">
              <strong>{{ t('advanced.fingerprint.profiles.off.title') }}</strong>
              <span class="fp-desc">{{ t('advanced.fingerprint.profiles.off.desc') }}</span>
            </div>
          </div>
          <UIcon v-if="selectedOs === 'off'" name="i-ph-check-circle-fill" class="size-5 shrink-0 text-emerald-400" aria-hidden="true" />
        </UButton>

        <div class="fp-grid">
          <UButton
            v-for="(spec, idx) in FINGERPRINT_OS_SPECS"
            :key="spec.id"
            color="neutral"
            variant="soft"
            class="fp-card"
            :ui="{ base: 'flex-col items-start justify-start text-start whitespace-normal h-auto p-3.5 rounded-2xl' }"
            :data-selected="selectedOs === spec.id"
            :aria-checked="selectedOs === spec.id"
            :style="{ '--stagger': `${idx * 50}ms` }"
            role="radio"
            @click="selectOs(spec.id)"
          >
            <Motion v-if="selectedOs === spec.id" as="span" layout-id="fp-os-ring" class="fp-active-ring" :transition="{ type: 'spring', duration: 0.34, bounce: 0 }" aria-hidden="true" />
            <div class="fp-card-top">
              <span class="fp-icon"><UIcon :name="spec.icon" aria-hidden="true" /></span>
              <UIcon v-if="selectedOs === spec.id" name="i-ph-check-circle-fill" class="size-5 text-emerald-400" aria-hidden="true" />
            </div>
            <strong>{{ t(`advanced.fingerprint.profiles.${spec.id}.title`) }}</strong>
            <span class="fp-desc">{{ t(`advanced.fingerprint.profiles.${spec.id}.desc`) }}</span>
            <code class="fp-spec">TTL {{ spec.ttl }} · MSS {{ mss.v4 }} · W{{ spec.wscale }}</code>
          </UButton>
        </div>
      </div>

      <FingerprintNetworkSwitch :model-value="selectedNet" :disabled="selectedOs === 'off'" @update:model-value="selectNet" />
      <FingerprintPreview v-if="activeSpec" :spec="activeSpec" :network="selectedNet" />

      <div class="fp-actions">
        <span v-if="saved && !dirty" role="status" class="fp-status text-success">
          <UIcon name="i-ph-check-circle" aria-hidden="true" />{{ t('common.saved') }}
        </span>
        <span v-else-if="dirty" role="status" class="fp-status text-muted">
          <span class="fp-dirty-dot" aria-hidden="true" />{{ t('advanced.fingerprint.unsaved') }}
        </span>
        <UButton class="ms-auto" color="primary" :loading="saving" :disabled="!state.enabled || !dirty" :label="t('common.save')" @click="save" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.fp-page { display: grid; gap: .8rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.fp-os-section { display: grid; gap: .5rem; }
.fp-section-label { margin: 0; font-size: .78rem; font-weight: 600; color: var(--text-muted); letter-spacing: 0.01em; }
.fp-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .6rem; }
.fp-card { position: relative; overflow: hidden; display: flex; flex-direction: column; align-items: flex-start; gap: .32rem; border: 1px solid var(--line); background: var(--surface-raised); color: var(--text); cursor: pointer; -webkit-tap-highlight-color: transparent; transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out), transform 150ms var(--ease-out); }
.fp-card[data-selected='true'] { border-color: transparent; }
.fp-card--off { flex-direction: row; align-items: center; }
.fp-off-left { position: relative; z-index: 1; display: flex; align-items: center; gap: .75rem; min-width: 0; }
.fp-off-copy { display: grid; gap: .1rem; min-width: 0; }
.fp-card-top { position: relative; z-index: 1; display: flex; align-items: center; justify-content: space-between; gap: .5rem; width: 100%; }
.fp-active-ring { position: absolute; inset: 0; border-radius: 16px; border: 1.5px solid color-mix(in srgb, var(--success, #90d4b2) 68%, transparent); background: color-mix(in srgb, var(--success, #90d4b2) 10%, transparent); pointer-events: none; }
@media (hover: hover) {
  .fp-card:hover:not([data-selected='true']) { border-color: var(--line-strong); background: var(--surface-hover); transform: translateY(-2px); }
}
.fp-card:active { transform: scale(var(--press-scale, 0.96)); }
.fp-card:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.fp-icon { position: relative; z-index: 1; display: grid; place-items: center; width: 2.25rem; height: 2.25rem; border-radius: 10px; font-size: 1.15rem; color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, var(--surface)); transition: color 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.fp-card[data-selected='true'] .fp-icon { color: var(--success, #90d4b2); background: color-mix(in srgb, var(--success, #90d4b2) 16%, var(--surface)); }
.fp-card strong { position: relative; z-index: 1; font-size: .92rem; color: var(--text-strong); }
.fp-desc { position: relative; z-index: 1; font-size: .76rem; color: var(--text-muted); line-height: 1.4; flex: 1; }
.fp-spec { position: relative; z-index: 1; font-family: var(--font-mono); font-size: .68rem; color: var(--text-faint); background: color-mix(in srgb, var(--canvas) 62%, transparent); padding: .22rem .5rem; border-radius: 6px; border: 1px solid var(--line); }
.fp-actions { display: flex; align-items: center; justify-content: space-between; gap: .75rem; padding-top: .2rem; }
.fp-status { display: flex; align-items: center; gap: .4rem; font-size: .82rem; }
.fp-dirty-dot { width: .5rem; height: .5rem; border-radius: 999px; background: var(--accent); }
@media (max-width: 480px) { .fp-grid { grid-template-columns: minmax(0, 1fr); } }
@media (prefers-reduced-motion: no-preference) {
  .fp-card { animation: fp-card-in 260ms cubic-bezier(0.2, 0, 0, 1) var(--stagger, 0ms) both; }
}
@keyframes fp-card-in { from { opacity: 0; transform: translate3d(0, 10px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
</style>
