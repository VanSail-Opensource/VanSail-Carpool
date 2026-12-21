<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import NetworkHeroScene from '@/components/advanced/NetworkHeroScene.vue'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

const { t } = useI18n()
const state = shallowRef<AdvancedFeatureState | null>(null)
const enabled = shallowRef(false)
const loading = shallowRef(true)
const saving = shallowRef(false)
const error = shallowRef<string | null>(null)
const saved = shallowRef(false)

const coverageRatio = computed(() => {
  if (!state.value || !state.value.totalNodes) return 0
  return Math.max(0, Math.min(1, state.value.eimNatCapableNodes / state.value.totalNodes))
})

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const value = await advancedApi.status()
    state.value = value
    enabled.value = value.eimNatEnabled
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
    state.value = await advancedApi.updateNetwork(state.value.fingerprintProfile, enabled.value)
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
  <div class="page eim-page">
    <AdvancedFeatureHero :tone="enabled ? 'success' : 'accent'">
      <template #badge>
        <UBadge :color="enabled ? 'success' : 'neutral'" variant="subtle">
          {{ enabled ? t('advanced.admin.modeOn') : t('advanced.admin.modeOff') }}
        </UBadge>
      </template>
      <template #title><h1>{{ t('advanced.eimNat.title') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.eimNat.subtitle') }}</p></template>
      <template #visual><NetworkHeroScene scene="eim-nat" :active="enabled" /></template>
    </AdvancedFeatureHero>

    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="compact" :rows="3" />
    <template v-else-if="state">
      <section class="eim-card">
        <div class="flex items-center justify-between gap-4">
          <USwitch v-model="enabled" :disabled="!state.enabled" :label="t('advanced.eimNat.toggleLabel')" @update:model-value="saved = false" />
          <span class="eim-dot" :data-active="enabled" aria-hidden="true" />
        </div>
        <div class="grid gap-1.5">
          <div class="eim-meter" aria-hidden="true">
            <span :style="{ transform: `scaleX(${coverageRatio})` }" />
          </div>
          <p class="text-xs font-mono text-muted">
            {{ t('advanced.eimNat.coverage', { capable: state.eimNatCapableNodes, total: state.totalNodes }) }}
          </p>
        </div>
        <p class="text-xs text-muted">{{ t('advanced.eimNat.hint') }}</p>
      </section>
      <div class="flex items-center justify-between gap-3">
        <span v-if="saved" role="status" class="text-sm text-success flex items-center gap-1.5">
          <UIcon name="i-ph-check-circle" aria-hidden="true" />{{ t('common.saved') }}
        </span>
        <UButton class="ms-auto" color="primary" :loading="saving" :disabled="!state.enabled" :label="t('common.save')" @click="save" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.eim-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.eim-card { display: grid; gap: .85rem; padding: 1.15rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); }
.eim-dot { width: .65rem; height: .65rem; border-radius: 999px; background: var(--line-strong); transition: background-color 220ms var(--ease-out), transform 220ms var(--ease-out); }
.eim-dot[data-active='true'] { background: var(--success, #90d4b2); }
.eim-meter { height: .36rem; border-radius: 999px; background: color-mix(in srgb, var(--line) 80%, transparent); overflow: hidden; }
.eim-meter > span { display: block; width: 100%; height: 100%; transform-origin: left center; background: linear-gradient(90deg, var(--accent), var(--success)); transition: transform 420ms cubic-bezier(0.2, 0, 0, 1); }
@media (prefers-reduced-motion: no-preference) {
  .eim-dot[data-active='true'] { animation: eim-pulse 2.2s ease-in-out infinite; }
}
@keyframes eim-pulse { 0%, 100% { transform: scale(1); opacity: 1; } 50% { transform: scale(1.3); opacity: 0.65; } }
</style>
