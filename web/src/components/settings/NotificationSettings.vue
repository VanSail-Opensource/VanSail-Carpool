<script setup lang="ts">
import type { UserPreferences } from '@/api/preferences'
import { usePreferencesStore } from '@/stores/preferences'
import SettingsSwitchRow from './SettingsSwitchRow.vue'

const store = usePreferencesStore()
const categories: readonly (keyof UserPreferences['notifications'])[] = ['combos', 'traffic', 'money', 'activity', 'account']
</script>

<template>
  <section v-if="store.value || store.loading" class="settings-section" aria-labelledby="notification-settings">
    <h2 id="notification-settings">{{ $t('settings.notifications.title') }}</h2>
    <USkeleton v-if="!store.value" class="h-48" />
    <template v-else>
      <SettingsSwitchRow v-for="category in categories" :key="category" :label="$t(`settings.notifications.${category}`)" :description="$t(`settings.notifications.${category}Hint`)" :enabled="store.value.notifications[category]" :disabled="store.blocked" :saving="store.pendingKey === `notifications.${category}`" @update="store.save({ notifications: { [category]: $event } })" />
    </template>
  </section>
</template>
