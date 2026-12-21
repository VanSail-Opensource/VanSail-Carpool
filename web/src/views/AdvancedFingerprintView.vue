<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import NetworkHeroScene from '@/components/advanced/NetworkHeroScene.vue'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'

const { t } = useI18n()
const profiles = [
  { id: 'off', spec: 'DEFAULT', icon: 'i-ph-minus-circle' },
  { id: 'win11', spec: 'TTL 128 · MSS 1460 · W8', icon: 'i-ph-windows-logo' },
  { id: 'macos', spec: 'TTL 64 · MSS 1460 · W6', icon: 'i-ph-apple-logo' },
  { id: 'android_cellular', spec: 'TTL 64 · MSS 1360 · W8', icon: 'i-ph-device-mobile' },
] as const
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
    <AdvancedFeatureHero :tone="selected === 'off' ? 'accent' : 'success'">
      <template #badge>
        <UBadge :color="selected === 'off' ? 'neutral' : 'success'" variant="subtle">
          {{ t(`advanced.fingerprint.profiles.${selected}.title`) }}
        </UBadge>
      </template>
      <template #title><h1>{{ t('advanced.fingerprint.title') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.fingerprint.uniformNotice') }}</p></template>
      <template v-if="state" #meta>
        <p class="text-xs font-mono">{{ t('advanced.fingerprint.coverage', { capable: state.fingerprintCapableNodes, total: state.totalNodes }) }}</p>
      </template>
      <template #visual><NetworkHeroScene scene="fingerprint" :profile="selected" /></template>
    </AdvancedFeatureHero>

    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />
    <template v-else-if="state">
      <div class="fp-grid" role="radiogroup" :aria-label="t('advanced.fingerprint.title')">
        <UButton
          v-for="(profile, idx) in profiles"
          :key="profile.id"
          color="neutral"
          variant="soft"
          class="fp-card"
          :ui="{ base: 'flex-col items-start justify-start text-start whitespace-normal h-auto p-4 rounded-2xl' }"
          :data-selected="selected === profile.id"
          :aria-checked="selected === profile.id"
          :style="{ '--stagger': `${idx * 55}ms` }"
          role="radio"
          @click="selected = profile.id; saved = false"
        >
          <div class="flex items-center justify-between gap-2 w-full">
            <span class="fp-icon"><UIcon :name="profile.icon" aria-hidden="true" /></span>
            <UIcon v-if="selected === profile.id" name="i-ph-check-circle-fill" class="size-5 text-emerald-400" aria-hidden="true" />
          </div>
          <strong>{{ t(`advanced.fingerprint.profiles.${profile.id}.title`) }}</strong>
          <span class="fp-desc">{{ t(`advanced.fingerprint.profiles.${profile.id}.desc`) }}</span>
          <code class="fp-spec">{{ profile.id === 'off' ? t('advanced.fingerprint.profiles.off.title') : profile.spec }}</code>
        </UButton>
      </div>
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
.fp-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.fp-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: .75rem; }
.fp-card { display: flex; flex-direction: column; align-items: flex-start; gap: .4rem; text-align: start; padding: 1rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); color: var(--text); cursor: pointer; transition: border-color 180ms var(--ease-out), background-color 180ms var(--ease-out), transform 160ms var(--ease-out); }
.fp-card[data-selected='true'] { border-color: color-mix(in srgb, var(--success, #90d4b2) 60%, var(--line)); background: color-mix(in srgb, var(--success, #90d4b2) 10%, var(--surface-raised)); }
@media (hover: hover) {
  .fp-card:hover:not([data-selected='true']) { border-color: var(--line-strong); background: var(--surface-hover); transform: translateY(-2px); }
}
.fp-card:active { transform: scale(var(--press-scale, 0.96)); }
.fp-card:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.fp-icon { display: grid; place-items: center; width: 2.25rem; height: 2.25rem; border-radius: 10px; font-size: 1.15rem; color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, var(--surface)); }
.fp-card[data-selected='true'] .fp-icon { color: var(--success); background: color-mix(in srgb, var(--success) 16%, var(--surface)); }
.fp-card strong { font-size: .94rem; color: var(--text-strong); }
.fp-desc { font-size: .78rem; color: var(--text-muted); line-height: 1.4; flex: 1; }
.fp-spec { font-family: var(--font-mono); font-size: .68rem; color: var(--text-faint); background: color-mix(in srgb, var(--canvas) 60%, transparent); padding: .2rem .45rem; border-radius: 6px; border: 1px solid var(--line); }
@media (prefers-reduced-motion: no-preference) {
  .fp-card { animation: fp-card-in 260ms cubic-bezier(0.2, 0, 0, 1) var(--stagger, 0ms) both; }
}
@keyframes fp-card-in { from { opacity: 0; transform: translate3d(0, 10px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
</style>
