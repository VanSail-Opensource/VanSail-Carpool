<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import FingerprintNetworkSwitch from '@/components/advanced/FingerprintNetworkSwitch.vue'
import FingerprintOsSelector from '@/components/advanced/FingerprintOsSelector.vue'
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

const isAdaptive = computed(() => selectedOs.value === 'adaptive')
const composed = computed(() => composeFingerprintProfile(selectedOs.value, selectedNet.value))
const activeSpec = computed(() => FINGERPRINT_OS_SPECS.find(item => item.id === selectedOs.value) ?? null)
const staticMss = computed(() => profileMSS(selectedNet.value === 'cellular' ? 'cellular' : 'normal') ?? { v4: 1460, v6: 1440 })
const dirty = computed(() => Boolean(state.value && composed.value !== state.value.fingerprintProfile))
const badgeLabel = computed(() => {
  const osTitle = t(`advanced.fingerprint.profiles.${selectedOs.value}.title`)
  if (selectedOs.value === 'off') return osTitle
  return `${osTitle} · ${t(`advanced.fingerprint.network.${selectedNet.value}.title`)}`
})

function applyParsed(profile: string | null | undefined): void {
  const parsed = splitFingerprintProfile(profile)
  selectedOs.value = parsed.os
  selectedNet.value = parsed.network
}

function selectOs(os: FingerprintOS): void {
  const prev = selectedOs.value
  selectedOs.value = os
  if (os === 'adaptive' && prev !== 'adaptive' && selectedNet.value !== 'cellular') selectedNet.value = 'passthrough'
  else if (os !== 'adaptive' && selectedNet.value === 'passthrough') selectedNet.value = 'normal'
  saved.value = false
}

function selectNet(net: FingerprintNetwork): void {
  selectedNet.value = net
  saved.value = false
}

function discard(): void {
  if (!state.value) return
  applyParsed(state.value.fingerprintProfile)
  saved.value = false
  error.value = null
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    state.value = await advancedApi.status()
    applyParsed(state.value.fingerprintProfile)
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
    applyParsed(state.value.fingerprintProfile)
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
        <p class="fp-coverage">{{ t('advanced.fingerprint.coverage', { capable: state.fingerprintCapableNodes, total: state.totalNodes }) }}</p>
      </template>
      <template #visual><NetworkHeroScene scene="fingerprint" :profile="composed" :cellular="selectedNet === 'cellular'" /></template>
    </AdvancedFeatureHero>

    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />
    <template v-else-if="state">
      <UAlert v-if="!state.enabled" color="info" variant="soft" :title="t('advanced.fingerprint.disabledNotice')" />
      <FingerprintOsSelector :model-value="selectedOs" :static-mss-v4="staticMss.v4" :disabled="!state.enabled" @update:model-value="selectOs" />
      <FingerprintNetworkSwitch :model-value="selectedNet" :is-adaptive="isAdaptive" :disabled="!state.enabled || selectedOs === 'off'" @update:model-value="selectNet" />
      <FingerprintPreview v-if="selectedOs !== 'off'" :spec="activeSpec" :is-adaptive="isAdaptive" :network="selectedNet" />

      <div class="fp-actions" :data-dirty="dirty ? 'true' : 'false'">
        <span v-if="saved && !dirty" role="status" class="fp-status text-success"><UIcon name="i-ph-check-circle" aria-hidden="true" />{{ t('common.saved') }}</span>
        <span v-else-if="dirty" role="status" class="fp-status text-muted"><span class="fp-dirty-dot" aria-hidden="true" />{{ t('advanced.fingerprint.unsaved') }}</span>
        <div class="fp-action-btns">
          <UButton v-if="dirty && !saving" color="neutral" variant="ghost" size="sm" :label="t('advanced.fingerprint.resetChanges')" @click="discard" />
          <UButton color="primary" :loading="saving" :disabled="!state.enabled || !dirty" :label="t('common.save')" @click="save" />
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.fp-page { display: grid; gap: .85rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.fp-coverage { margin: .1rem 0 0; font-family: var(--font-mono); font-size: .74rem; color: var(--text-strong); opacity: 0.84; font-variant-numeric: tabular-nums; }
.fp-actions { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .75rem; padding: .65rem .85rem; border-radius: 14px; border: 1px solid var(--line); background: var(--surface-raised); transition: border-color 180ms var(--ease-out); }
.fp-actions[data-dirty='true'] { border-color: color-mix(in srgb, var(--accent) 42%, var(--line)); }
.fp-status { display: flex; align-items: center; gap: .4rem; font-size: .82rem; min-width: 0; }
.fp-action-btns { display: flex; align-items: center; gap: .5rem; margin-inline-start: auto; }
.fp-dirty-dot { width: .5rem; height: .5rem; border-radius: 999px; background: var(--accent); flex-shrink: 0; }
</style>
