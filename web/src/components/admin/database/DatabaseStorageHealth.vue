<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { computed, onMounted, shallowRef } from 'vue'
import { adminAdvancedApi, type StorageHealthSnapshot } from '@/api/advanced'
import { localizedError, useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'

type StorageRow = StorageHealthSnapshot['tables'][number]

const { t } = useI18n()
const snapshot = shallowRef<StorageHealthSnapshot | null>(null)
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)

const columns = computed<TableColumn<StorageRow>[]>(() => [
  { accessorKey: 'table', header: t('advanced.admin.colTable') },
  { id: 'size', header: t('advanced.admin.colSize') },
  { accessorKey: 'liveTuples', header: t('advanced.admin.colLive') },
  { accessorKey: 'deadTuples', header: t('advanced.admin.colDead') },
  { id: 'deadRatio', header: t('advanced.admin.deadRatio') },
])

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
      <UTable :data="snapshot.tables" :columns="columns" class="admin-table" role="region" tabindex="0" :aria-label="t('advanced.admin.storageTitle')">
        <template #table-cell="{ row }">
          <span class="font-mono text-xs">{{ row.original.table }}</span>
        </template>
        <template #size-cell="{ row }">
          <span class="font-mono text-xs">{{ sizeLabel(row.original.totalBytes) }}</span>
        </template>
        <template #liveTuples-cell="{ row }">
          <span class="font-mono text-xs">{{ row.original.liveTuples }}</span>
        </template>
        <template #deadTuples-cell="{ row }">
          <span class="font-mono text-xs">{{ row.original.deadTuples }}</span>
        </template>
        <template #deadRatio-cell="{ row }">
          <span class="font-mono text-xs">{{ row.original.deadRatioPct.toFixed(1) }}%</span>
          <UBadge v-if="row.original.needsAttention" color="warning" variant="subtle" size="xs" class="ms-1.5">
            {{ t('advanced.admin.needsAttention') }}
          </UBadge>
        </template>
      </UTable>
    </div>
  </section>
</template>

<style scoped>
.storage-health-card { display: grid; gap: .75rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); margin-bottom: 1rem; }
.storage-health-card h3 { margin: 0; font-size: .95rem; font-weight: 650; }
.storage-table-wrap { overflow-x: auto; }
</style>
