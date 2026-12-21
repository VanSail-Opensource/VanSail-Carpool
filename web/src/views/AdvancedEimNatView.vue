<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

const { t } = useI18n()
const state = shallowRef<AdvancedFeatureState | null>(null)
const enabled = shallowRef(false)
const loading = shallowRef(true)
const saving = shallowRef(false)
const error = shallowRef<string | null>(null)
const saved = shallowRef(false)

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
    <header class="page-header">
      <h1>{{ t('advanced.eimNat.title') }}</h1>
      <p class="text-sm text-muted">{{ t('advanced.eimNat.subtitle') }}</p>
    </header>
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="compact" :rows="3" />
    <template v-else-if="state">
      <section class="eim-card">
        <div class="flex items-center justify-between gap-4">
          <USwitch v-model="enabled" :disabled="!state.enabled" :label="t('advanced.eimNat.toggleLabel')" />
        </div>
        <p class="text-xs font-mono text-muted">
          {{ t('advanced.eimNat.coverage', { capable: state.eimNatCapableNodes, total: state.totalNodes }) }}
        </p>
        <p class="text-xs text-muted">{{ t('advanced.eimNat.hint') }}</p>
      </section>
      <div class="flex items-center justify-between gap-3">
        <span v-if="saved" class="text-sm text-success">{{ t('common.saved') }}</span>
        <UButton class="ms-auto" color="primary" :loading="saving" :disabled="!state.enabled" :label="t('common.save')" @click="save" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.eim-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: var(--mobile-nav-clearance, 2.5rem); }
.eim-card { display: grid; gap: .75rem; padding: 1.1rem; border-radius: 12px; border: 1px solid var(--line); background: var(--surface-raised); }
</style>
