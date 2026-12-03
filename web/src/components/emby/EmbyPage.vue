<script setup lang="ts">
import InlineNotice from '@/components/common/InlineNotice.vue'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { useEmby } from '@/composables/useEmby'
import EmbyPreferencesPanel from './EmbyPreferencesPanel.vue'
import EmbySetupPanel from './EmbySetupPanel.vue'

const { overview, loading, busy, blocked, receipt, checking, error, message, load, setup, updatePreferences, changePassword, refreshOperation } = useEmby()
</script>

<template>
  <div class="page page--emby">
    <header class="page-header"><h1>{{ $t('emby.title') }}</h1></header>
    <LoadingPlaceholder v-if="loading" variant="form" :rows="2" />
    <template v-else-if="overview">
      <OperationStatusNotice :receipt="receipt" :error="error" :checking="checking" :message="message" @refresh="refreshOperation" />
      <InlineNotice v-if="!overview.configured" tone="warning" :title="$t('emby.notConfigured')">{{ $t('emby.notConfiguredHint') }}</InlineNotice>
      <EmbyPreferencesPanel
        v-if="overview.account && !(overview.account.status === 'failed' && !overview.account.retryable)"
        :account="overview.account"
        :ratings="overview.ratings"
        :libraries="overview.libraries"
        :busy="busy"
        :blocked="blocked"
        @save="updatePreferences"
        @change-password="changePassword"
      />
      <EmbySetupPanel
        v-else-if="overview.configured"
        :price="overview.setupPrice"
        :ratings="overview.ratings"
        :libraries="overview.libraries"
        :busy="busy === 'setup'"
        :blocked="blocked"
        @setup="setup"
      />
    </template>
    <div v-else class="error-state" role="alert"><h2>{{ $t('emby.unavailable') }}</h2><p>{{ error }}</p><UButton :label="$t('common.tryAgain')" data-haptic="retry" @click="load" /></div>
  </div>
</template>
