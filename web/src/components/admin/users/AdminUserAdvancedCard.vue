<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { adminAdvancedApi, type AdminUserAdvancedView } from '@/api/advanced'
import { splitFingerprintProfile } from '@/components/advanced/fingerprintProfiles'
import { localizedError, useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ userId: string }>()
const { t } = useI18n()
function profileLabel(value?: string | null): string {
  const { os, network } = splitFingerprintProfile(value)
  const osLabel = t(`advanced.fingerprint.profiles.${os}.title`)
  return os === 'off' ? osLabel : `${osLabel} · ${t(`advanced.fingerprint.network.${network}.title`)}`
}
const data = shallowRef<AdminUserAdvancedView | null>(null)
const loading = shallowRef(true)
const busy = shallowRef(false)
const error = shallowRef<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    data.value = await adminAdvancedApi.userAdvanced(props.userId)
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

async function forceReset(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = null
  try {
    await adminAdvancedApi.resetUserAdvanced(props.userId)
    await load()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    busy.value = false
  }
}

async function clearCooldown(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = null
  try {
    await adminAdvancedApi.clearUserCooldown(props.userId)
    await load()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    busy.value = false
  }
}

onMounted(() => void load())
</script>

<template>
  <section class="admin-adv-card">
    <header class="flex items-center justify-between gap-2 flex-wrap">
      <h3>{{ t('advanced.admin.userCardTitle') }}</h3>
      <UButton variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :loading="loading" :aria-label="t('common.refresh')" @click="load" />
    </header>
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <template v-if="data">
      <dl class="admin-adv-grid">
        <div><dt>{{ t('advanced.title') }}</dt><dd><UBadge :color="data.state.enabled ? 'success' : 'neutral'" variant="subtle">{{ data.state.enabled ? t('advanced.admin.modeOn') : t('advanced.admin.modeOff') }}</UBadge></dd></div>
        <div><dt>{{ t('advanced.hub.fingerprintCard') }}</dt><dd>{{ profileLabel(data.state.fingerprintProfile) }}</dd></div>
        <div><dt>{{ t('advanced.hub.eimNatCard') }}</dt><dd>{{ data.state.eimNatEnabled ? t('advanced.admin.modeOn') : t('advanced.admin.modeOff') }}</dd></div>
        <div><dt>{{ t('advanced.abuseScore.maxScore') }}</dt><dd class="font-mono">{{ data.maxScore != null ? data.maxScore.toFixed(2) : '—' }} <span v-if="data.nodeName" class="text-xs text-muted">({{ data.nodeName }})</span></dd></div>
        <div v-if="data.state.cooldownUntil"><dt>{{ t('advanced.warning.cooldownTitle') }}</dt><dd class="text-xs font-mono">{{ formatDateTime(data.state.cooldownUntil) }}</dd></div>
      </dl>
      <div class="flex flex-wrap gap-2">
        <UButton color="error" variant="soft" size="sm" :loading="busy" :label="t('advanced.admin.forceReset')" @click="forceReset" />
        <UButton v-if="data.state.cooldownUntil" color="neutral" variant="outline" size="sm" :loading="busy" :label="t('advanced.admin.clearCooldown')" @click="clearCooldown" />
      </div>
      <ol v-if="data.logs.length" class="admin-adv-logs">
        <li v-for="entry in data.logs" :key="entry.id">
          <UBadge :color="entry.direction === 'escalate' ? 'error' : 'success'" variant="subtle" size="xs">{{ t(`advanced.abuseLogs.${entry.direction}`) }}</UBadge>
          <strong>{{ entry.nodeName }}</strong>
          <span class="font-mono">{{ entry.score.toFixed(2) }}</span>
          <span class="text-muted">{{ entry.actionSummary }}</span>
          <time class="ms-auto text-xs text-muted">{{ formatDateTime(entry.occurredAt) }}</time>
        </li>
      </ol>
    </template>
  </section>
</template>

<style scoped>
.admin-adv-card { display: grid; gap: .75rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); }
.admin-adv-card h3 { margin: 0; font-size: .95rem; font-weight: 650; }
.admin-adv-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: .6rem; margin: 0; }
.admin-adv-grid dt { font-size: .72rem; color: var(--text-muted); }
.admin-adv-grid dd { margin: .15rem 0 0; font-size: .88rem; }
.admin-adv-logs { list-style: none; padding: .6rem 0 0; margin: 0; border-top: 1px solid var(--line); display: grid; gap: .4rem; font-size: .8rem; }
.admin-adv-logs li { display: flex; flex-wrap: wrap; align-items: center; gap: .45rem; }
</style>
