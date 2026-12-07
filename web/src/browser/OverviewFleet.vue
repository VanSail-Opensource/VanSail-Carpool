<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'
import { api } from '@/api/client'
import type { StatisticsNodesSnapshot } from '@/api/types'
import { localizedError, useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const snapshot = shallowRef<StatisticsNodesSnapshot | null>(null)
const loading = shallowRef(true)
const error = shallowRef('')
let controller: globalThis.AbortController | undefined

const online = computed(() => snapshot.value?.nodes.filter(node => node.online).length ?? 0)
const unavailable = computed(() => snapshot.value?.nodes.filter(node => !node.online) ?? [])
const availabilityPercent = computed(() => {
  const total = snapshot.value?.nodes.length ?? 0
  return total ? Math.round((online.value / total) * 100) : 0
})

async function refresh(): Promise<void> {
  if (controller) return
  const request = new globalThis.AbortController()
  controller = request
  loading.value = true
  error.value = ''
  try {
    const value = await api.getStatisticsNodes(request.signal)
    if (!request.signal.aborted) snapshot.value = value
  } catch (caught) {
    if (!request.signal.aborted) error.value = localizedError(caught, 'statistics.nodesLoadFailed')
  } finally {
    if (!request.signal.aborted) loading.value = false
    controller = undefined
  }
}

onMounted(() => { void refresh() })
onScopeDispose(() => controller?.abort())
</script>

<template>
  <section class="ops-fleet">
    <div class="ops-fleet__heading">
      <div class="ops-fleet__title">
        <h2>{{ t('browser.overview.fleet') }}</h2>
        <span
          v-if="snapshot && snapshot.nodes.length"
          class="status-badge"
          :class="unavailable.length ? 'status-badge--warning' : 'status-badge--success'"
        >
          {{ unavailable.length ? t('browser.overview.degraded', { count: unavailable.length }) : t('browser.overview.allOnline') }}
        </span>
      </div>
      <UButton color="neutral" variant="outline" size="sm" icon="i-ph-arrows-clockwise" :loading="loading" :disabled="loading" :label="t('common.refresh')" @click="refresh" />
    </div>

    <p v-if="error" role="alert" class="ops-fleet__error">{{ error }}</p>
    <p v-if="!snapshot && loading" role="status" class="ops-fleet__note">{{ t('common.loading') }}</p>

    <template v-if="snapshot">
      <p v-if="snapshot.stale || error" class="ops-fleet__previous">{{ t('statistics.lastKnown') }}</p>
      <dl class="ops-fleet__numbers">
        <div class="ops-fleet__metric">
          <dt>{{ t('browser.overview.inventory') }}</dt>
          <dd>{{ snapshot.nodes.length }}</dd>
        </div>
        <div class="ops-fleet__metric ops-fleet__metric--online">
          <dt>{{ t('statistics.online') }}</dt>
          <dd>{{ online }}</dd>
        </div>
        <div class="ops-fleet__metric" :class="{ 'ops-fleet__metric--warn': unavailable.length > 0 }">
          <dt>{{ t('browser.overview.offline') }}</dt>
          <dd>{{ unavailable.length }}</dd>
        </div>
      </dl>

      <div v-if="snapshot.nodes.length" class="ops-fleet__meter">
        <div class="ops-fleet__meter-labels">
          <span>{{ t('browser.overview.healthRate') }}</span>
          <span class="ops-fleet__meter-value">{{ availabilityPercent }}%</span>
        </div>
        <div class="ops-fleet__bar" role="progressbar" :aria-valuenow="availabilityPercent" aria-valuemin="0" aria-valuemax="100" :aria-label="t('browser.overview.healthRate')">
          <span class="ops-fleet__bar-fill" :style="{ width: `${availabilityPercent}%` }" />
        </div>
      </div>

      <p v-if="!snapshot.nodes.length" class="ops-fleet__note">{{ t('browser.overview.noNodes') }}</p>
      <ul v-else-if="unavailable.length" class="ops-fleet__names" :aria-label="t('browser.overview.offline')">
        <li v-for="node in unavailable.slice(0, 4)" :key="node.uuid">{{ node.name }}</li>
        <li v-if="unavailable.length > 4">{{ t('browser.overview.more', { count: unavailable.length - 4 }) }}</li>
      </ul>
    </template>

    <footer>
      <time v-if="snapshot" :datetime="snapshot.generatedAt">{{ t('statistics.updatedAt', { date: formatDateTime(snapshot.generatedAt) }) }}</time>
      <RouterLink class="ops-fleet__manage" to="/admin/xnode?xnodeTab=nodes">
        <span>{{ t('browser.overview.manageNodes') }}</span>
        <UIcon name="i-ph-arrow-right" aria-hidden="true" />
      </RouterLink>
    </footer>
  </section>
</template>
