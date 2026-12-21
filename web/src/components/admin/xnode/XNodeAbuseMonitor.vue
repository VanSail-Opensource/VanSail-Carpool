<script setup lang="ts">
import { computed, onMounted, reactive, shallowRef } from 'vue'
import { adminAdvancedApi, type AbuseEventRecord } from '@/api/advanced'
import { localizedError, useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const events = shallowRef<AbuseEventRecord[]>([])
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)
const notice = shallowRef<string | null>(null)
const overrideForm = reactive({
  userId: '',
  action: 'deescalate' as 'exempt' | 'deescalate' | 'unban' | 'reset',
  reason: '',
  durationSeconds: 3600,
})
const sending = shallowRef(false)
const actionItems = ['exempt', 'deescalate', 'unban', 'reset'].map(value => ({ value, label: value }))

const hasDrift = computed(() => events.value.some(ev => ev.eventType === 'abuse.model_drift'))

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    const res = await adminAdvancedApi.abuseEvents(50)
    events.value = res.events
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

async function sendOverride(): Promise<void> {
  if (!overrideForm.userId.trim() || sending.value) return
  sending.value = true
  error.value = null
  notice.value = null
  try {
    await adminAdvancedApi.abuseOverride({
      userId: overrideForm.userId.trim(),
      action: overrideForm.action,
      reason: overrideForm.reason.trim(),
      durationSeconds: overrideForm.durationSeconds,
    })
    notice.value = t('common.saved')
    await load()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    sending.value = false
  }
}

onMounted(() => void load())
</script>

<template>
  <section class="abuse-monitor">
    <UAlert v-if="hasDrift" color="error" variant="soft" icon="i-ph-warning" :title="t('advanced.admin.driftBanner')" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <UAlert v-if="notice" color="success" variant="soft" :title="notice" />

    <section class="monitor-card">
      <h3>{{ t('advanced.admin.overrideTitle') }}</h3>
      <div class="override-grid">
        <UFormField :label="t('advanced.admin.userId')"><UInput v-model="overrideForm.userId" class="w-full font-mono" /></UFormField>
        <UFormField :label="t('advanced.admin.overrideAction')"><USelect v-model="overrideForm.action" :items="actionItems" class="w-full" /></UFormField>
        <UFormField :label="t('advanced.admin.overrideReason')"><UInput v-model="overrideForm.reason" class="w-full" /></UFormField>
        <div class="flex items-end"><UButton color="primary" :loading="sending" :disabled="!overrideForm.userId.trim()" :label="t('advanced.admin.overrideSend')" @click="sendOverride" /></div>
      </div>
    </section>

    <section class="monitor-card">
      <header class="flex items-center justify-between gap-3">
        <h3>{{ t('advanced.admin.eventsTitle') }}</h3>
        <UButton variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :loading="loading" :aria-label="t('common.refresh')" @click="load" />
      </header>
      <div class="events-wrap">
        <table class="events-table">
          <thead>
            <tr>
              <th>{{ t('advanced.admin.colNode') }}</th>
              <th>{{ t('advanced.admin.colType') }}</th>
              <th>{{ t('advanced.admin.colUser') }}</th>
              <th>{{ t('advanced.admin.colTime') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ev in events" :key="ev.id" v-memo="[ev.id, ev.eventType, ev.createdAt]">
              <td>{{ ev.nodeName }}</td>
              <td><UBadge :color="ev.eventType === 'abuse.model_drift' ? 'error' : 'neutral'" variant="subtle" size="xs">{{ ev.eventType }}</UBadge></td>
              <td class="font-mono text-xs">{{ ev.userId || '—' }}</td>
              <td class="text-xs text-muted whitespace-nowrap">{{ formatDateTime(ev.createdAt) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </section>
</template>

<style scoped>
.abuse-monitor { display: grid; gap: 1rem; }
.monitor-card { display: grid; gap: .75rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); }
.monitor-card h3 { margin: 0; font-weight: 650; }
.override-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: .75rem; }
.events-wrap { overflow-x: auto; }
.events-table { width: 100%; border-collapse: collapse; font-size: .82rem; }
.events-table th, .events-table td { padding: .5rem .65rem; border-bottom: 1px solid var(--line); text-align: start; }
</style>
