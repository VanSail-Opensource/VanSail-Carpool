<script setup lang="ts">
import { computed, onMounted } from 'vue'
import type { JobRecord } from '@/api/types'
import { useAdminSection } from '@/composables/useAdminSection'
import { useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import { adminGroups } from './navigation'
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

const shortcuts = computed(() => adminGroups.slice(1).flatMap<{ value: string; labelKey: string; icon: string }>(group => [...group.sections]))
</script>

<template>
  <div class="ops-home">
    <header class="ops-home__heading">
      <h1>{{ t('browser.overview.title') }}</h1>
      <p>{{ t('browser.overview.subtitle') }}</p>
    </header>

    <OverviewFleet />

    <div class="ops-home__columns">
      <section class="ops-home__section">
        <div class="ops-home__section-heading">
          <h2>{{ t('browser.overview.tasks') }}</h2>
        </div>
        <ul class="ops-home__tasks">
          <li v-for="task in tasks" :key="task.key">
            <RouterLink :to="task.to">
              <span class="ops-home__icon"><UIcon :name="task.icon" aria-hidden="true" /></span>
              <span class="ops-home__task-copy">
                <strong>{{ t(`browser.overview.${task.key}`) }}</strong>
                <small>{{ t(`browser.overview.${task.key}Hint`) }}</small>
              </span>
              <UIcon class="ops-home__chevron" name="i-ph-caret-right" aria-hidden="true" />
            </RouterLink>
          </li>
        </ul>
      </section>

      <section class="ops-home__section">
        <div class="ops-home__section-heading">
          <h2>{{ t('browser.overview.recent') }}</h2>
          <UButton to="/admin/backups?backupsTab=jobs&jobStatus=failed" variant="link" color="neutral" trailing-icon="i-ph-arrow-right" :label="t('browser.overview.reviewJobs')" />
        </div>
        <p v-if="jobs.error.value" role="alert" class="ops-home__message">
          {{ jobs.error.value }}
          <UButton variant="link" :label="t('common.tryAgain')" @click="jobs.load()" />
        </p>
        <p v-else-if="jobs.loading.value" role="status" class="ops-home__message">{{ t('common.loading') }}</p>
        <ol v-else-if="jobs.items.value.length" class="ops-home__events">
          <li v-for="job in jobs.items.value" :key="job.id">
            <div>
              <strong>{{ job.kind }}</strong>
              <small>{{ t('browser.overview.attempts', { count: job.attempts }) }}</small>
            </div>
            <time :datetime="job.updatedAt">{{ formatDateTime(job.updatedAt) }}</time>
          </li>
        </ol>
        <div v-else class="ops-home__healthy">
          <UIcon name="i-ph-check-circle" aria-hidden="true" />
          <div>
            <strong>{{ t('browser.overview.noJobs') }}</strong>
            <p>{{ t('browser.overview.healthyStatus') }}</p>
          </div>
        </div>
      </section>
    </div>

    <section class="ops-home__section">
      <div class="ops-home__section-heading">
        <h2>{{ t('browser.overview.workspaces') }}</h2>
      </div>
      <ul class="ops-home__directory">
        <li v-for="item in shortcuts" :key="item.value">
          <RouterLink :to="`/admin/${item.value}`" class="ops-home__shortcut">
            <UIcon :name="item.icon" aria-hidden="true" />
            <span>{{ t(item.labelKey) }}</span>
          </RouterLink>
        </li>
      </ul>
    </section>
  </div>
</template>
