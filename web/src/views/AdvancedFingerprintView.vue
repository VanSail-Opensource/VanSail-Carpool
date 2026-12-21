<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

const { t } = useI18n()
const profiles = ['off', 'win11', 'macos', 'android_cellular'] as const
const state = shallowRef<AdvancedFeatureState | null>(null)
const selected = shallowRef<AdvancedFeatureState['fingerprintProfile']>('off')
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
    selected.value = value.fingerprintProfile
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
    state.value = await advancedApi.updateNetwork(selected.value, state.value.eimNatEnabled)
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
    <header class="page-header">
      <h1>{{ t('advanced.fingerprint.title') }}</h1>
      <p class="text-sm text-muted">{{ t('advanced.fingerprint.uniformNotice') }}</p>
    </header>
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />
    <template v-else-if="state">
      <p class="text-xs font-mono text-muted">
        {{ t('advanced.fingerprint.coverage', { capable: state.fingerprintCapableNodes, total: state.totalNodes }) }}
      </p>
      <div class="fp-grid" role="radiogroup" :aria-label="t('advanced.fingerprint.title')">
        <UButton
          v-for="profile in profiles"
          :key="profile"
          color="neutral"
          variant="soft"
          class="fp-card"
          :data-selected="selected === profile"
          :aria-checked="selected === profile"
          role="radio"
          @click="selected = profile"
        >
          <strong>{{ t(`advanced.fingerprint.profiles.${profile}.title`) }}</strong>
          <span>{{ t(`advanced.fingerprint.profiles.${profile}.desc`) }}</span>
        </UButton>
      </div>
      <div class="flex items-center justify-between gap-3">
        <span v-if="saved" class="text-sm text-success">{{ t('common.saved') }}</span>
        <UButton class="ms-auto" color="primary" :loading="saving" :disabled="!state.enabled" :label="t('common.save')" @click="save" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.fp-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: var(--mobile-nav-clearance, 2.5rem); }
.fp-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: .75rem; }
.fp-card { display: grid; gap: .3rem; text-align: start; padding: 1rem; border-radius: 12px; border: 1px solid var(--line); background: var(--surface-raised); cursor: pointer; }
.fp-card[data-selected='true'] { border-color: var(--accent, #10b981); background: color-mix(in srgb, var(--accent, #10b981) 10%, var(--surface-raised)); }
.fp-card strong { font-size: .92rem; }
.fp-card span { font-size: .78rem; color: var(--text-muted); }
</style>
