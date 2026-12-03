<script setup lang="ts">
import { onMounted } from 'vue'
import type { JobRecord } from '@/api/types'
import { useAdminSection } from '@/composables/useAdminSection'
import { useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import OverviewFleet from './OverviewFleet.vue'
import './overview.css'

const { t } = useI18n()
const jobs = useAdminSection<JobRecord>('jobs', { immediate: false })
onMounted(() => { void jobs.load({ limit: 5, status: 'failed' }) })
const tasks = [
  { key: 'member', to: '/admin/users', icon: 'i-ph-users-bold' },
  { key: 'offers', to: '/admin/catalog', icon: 'i-ph-package-bold' },
  { key: 'payments', to: '/admin/settings?settingsTab=payments', icon: 'i-ph-currency-circle-dollar-bold' },
  { key: 'pricing', to: '/admin/pricing/operations', icon: 'i-ph-chart-line-bold' },
]
</script>

<template>
  <div class="ops-home">
    <header class="ops-home__heading"><h1>{{ t('browser.overview.title') }}</h1></header>
    <OverviewFleet />
    <div class="ops-home__columns">
      <section class="ops-home__section">
        <h2>{{ t('browser.overview.tasks') }}</h2>
        <ul class="ops-home__tasks">
          <li v-for="task in tasks" :key="task.key">
            <RouterLink :to="task.to">
              <span class="ops-home__icon"><UIcon :name="task.icon" aria-hidden="true" /></span>
              <span class="ops-home__task-copy"><strong>{{ t(`browser.overview.${task.key}`) }}</strong><small>{{ t(`browser.overview.${task.key}Hint`) }}</small></span>
              <UIcon name="i-ph-arrow-right" aria-hidden="true" />
            </RouterLink>
          </li>
        </ul>
      </section>
      <section class="ops-home__section">
        <div class="ops-home__section-heading"><h2>{{ t('browser.overview.recent') }}</h2><UButton to="/admin/backups?backupsTab=jobs&jobStatus=failed" variant="link" color="neutral" trailing-icon="i-ph-arrow-right" :label="t('browser.overview.reviewJobs')" /></div>
        <p v-if="jobs.error.value" role="alert" class="ops-home__message">{{ jobs.error.value }} <UButton variant="link" :label="t('common.tryAgain')" @click="jobs.load()" /></p>
        <p v-if="jobs.loading.value" role="status" class="ops-home__message">{{ t('common.loading') }}</p>
        <ol v-else-if="jobs.items.value.length" class="ops-home__events">
          <li v-for="job in jobs.items.value" :key="job.id">
            <div><strong>{{ job.kind }}</strong><small>{{ t('browser.overview.attempts', { count: job.attempts }) }}</small></div>
            <time :datetime="job.updatedAt">{{ formatDateTime(job.updatedAt) }}</time>
          </li>
        </ol>
        <p v-else-if="!jobs.error.value" class="ops-home__message">{{ t('browser.overview.noJobs') }}</p>
      </section>
    </div>
  </div>
</template>
