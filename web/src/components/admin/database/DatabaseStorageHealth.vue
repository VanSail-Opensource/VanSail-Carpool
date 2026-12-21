<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'
import { adminAdvancedApi, type StorageHealthSnapshot } from '@/api/advanced'
import { localizedError, useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'

const { t } = useI18n()
const snapshot = shallowRef<StorageHealthSnapshot | null>(null)
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    snapshot.value = await adminAdvancedApi.storageHealth()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

function sizeLabel(raw: string): string {
  const num = Number(raw)
  return Number.isFinite(num) ? formatBytes(num) : raw
}

onMounted(() => void load())
</script>

<template>
  <section class="storage-health-card">
    <header class="flex items-center justify-between gap-2 flex-wrap">
      <div class="flex items-center gap-2 flex-wrap">
        <h3>{{ t('advanced.admin.storageTitle') }}</h3>
        <template v-if="snapshot">
          <UBadge :color="snapshot.lz4Enabled ? 'success' : 'neutral'" variant="subtle" size="xs">
            {{ snapshot.lz4Enabled ? t('advanced.admin.lz4Enabled') : t('advanced.admin.lz4Unavailable') }}
          </UBadge>
          <UBadge color="info" variant="subtle" size="xs">
            {{ t('advanced.admin.brinCount', { count: snapshot.brinCount }) }}
          </UBadge>
        </template>
      </div>
      <UButton variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :loading="loading" :aria-label="t('common.refresh')" @click="load" />
    </header>
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <div v-if="snapshot?.tables.length" class="storage-table-wrap">
      <table class="storage-table">
        <thead>
          <tr>
            <th>{{ t('advanced.admin.colTable') }}</th>
            <th>{{ t('advanced.admin.colSize') }}</th>
            <th>{{ t('advanced.admin.colLive') }}</th>
            <th>{{ t('advanced.admin.colDead') }}</th>
            <th>{{ t('advanced.admin.deadRatio') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in snapshot.tables" :key="row.table" v-memo="[row.table, row.totalBytes, row.deadRatioPct, row.needsAttention]">
            <td class="font-mono text-xs">{{ row.table }}</td>
            <td class="font-mono text-xs">{{ sizeLabel(row.totalBytes) }}</td>
            <td class="font-mono text-xs">{{ row.liveTuples }}</td>
            <td class="font-mono text-xs">{{ row.deadTuples }}</td>
            <td class="font-mono text-xs">
              <span>{{ row.deadRatioPct.toFixed(1) }}%</span>
              <UBadge v-if="row.needsAttention" color="warning" variant="subtle" size="xs" class="ms-1.5">
                {{ t('advanced.admin.needsAttention') }}
              </UBadge>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<style scoped>
.storage-health-card { display: grid; gap: .75rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); margin-bottom: 1rem; }
.storage-health-card h3 { margin: 0; font-size: .95rem; font-weight: 650; }
.storage-table-wrap { overflow-x: auto; }
.storage-table { width: 100%; border-collapse: collapse; font-size: .8rem; }
.storage-table th, .storage-table td { padding: .45rem .6rem; border-bottom: 1px solid var(--line); text-align: start; }
</style>
