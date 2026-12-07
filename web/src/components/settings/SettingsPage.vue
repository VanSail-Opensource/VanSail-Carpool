<script setup lang="ts">
import { onMounted } from 'vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import LanguageControl from '@/components/layout/LanguageControl.vue'
import CurrencyControl from '@/components/layout/CurrencyControl.vue'
import { usePreferencesStore } from '@/stores/preferences'
import { useSessionStore } from '@/stores/session'
import NotificationSettings from './NotificationSettings.vue'
import SettingsSwitchRow from './SettingsSwitchRow.vue'
import GroupMemberTagEditor from './GroupMemberTagEditor.vue'
import SettingsComboControls from './SettingsComboControls.vue'
import SettingsPAYGControls from './SettingsPAYGControls.vue'
import SettingsTelegramSection from './SettingsTelegramSection.vue'
import SettingsNavigationRow from './SettingsNavigationRow.vue'
import { useSettings } from './useSettings'

const preferences = usePreferencesStore()
const session = useSessionStore()
const settings = useSettings()
onMounted(() => void preferences.refresh())
</script>

<template>
  <div class="page settings-page">
    <header class="page-header"><h1>{{ $t('settings.title') }}</h1></header>
    <div class="settings-entrances">
      <SettingsNavigationRow v-if="session.isAdmin" icon="i-ph-shield-check-bold" :label="$t('browser.adminAccess')" path="/settings/admin-access" />
      <SettingsNavigationRow icon="i-ph-sliders-horizontal-bold" :label="$t('diy.title')" path="/settings/diy" />
    </div>
    <InlineNotice v-if="preferences.error" tone="warning">{{ preferences.error }}<UButton variant="link" :label="$t('common.tryAgain')" @click="preferences.refresh()" /></InlineNotice>
    <p v-if="preferences.loading && !preferences.value" class="sr-only" role="status">{{ $t('common.loading') }}</p>
    <div class="settings-groups">
      <NotificationSettings />
      <section class="settings-section">
        <h2>{{ $t('settings.subscription') }}</h2>
        <SettingsComboControls />
        <SettingsPAYGControls />
      </section>
      <section class="settings-section">
        <h2>{{ $t('settings.display') }}</h2>
        <template v-if="preferences.value?.activeCombo">
          <SettingsSwitchRow :label="$t('settings.showAroundTx')" :enabled="preferences.value.showAroundTx" :disabled="preferences.blocked" @update="preferences.save({ showAroundTx: $event })" />
          <SettingsSwitchRow :label="$t('settings.showActivity')" :enabled="preferences.value.showActivity" :disabled="preferences.blocked" @update="preferences.save({ showActivity: $event })" />
        </template>
        <div class="settings-selectors"><LanguageControl show-label /><CurrencyControl show-label /></div>
      </section>
      <SettingsTelegramSection />
      <section class="settings-section">
        <h2>{{ $t('settings.community') }}</h2>
        <SettingsSwitchRow v-if="preferences.value" :label="$t('settings.showReferralUsername')" :description="$t('settings.showReferralUsernameHint')" :enabled="preferences.value.showReferralUsername" :disabled="preferences.blocked" @update="preferences.save({ showReferralUsername: $event })" />
        <USkeleton v-if="settings.tagLoading.value" class="h-12" />
        <GroupMemberTagEditor v-else-if="settings.tag.value?.groupJoined" :state="settings.tag.value" :saving="settings.tagSaving.value" :disabled="settings.tagBlocked.value" :error="settings.tagError.value" @save="settings.saveTag" />
        <InlineNotice v-if="settings.tagError.value && !settings.tag.value?.groupJoined" tone="warning">{{ settings.tagError.value }}<UButton variant="link" :label="$t('common.tryAgain')" @click="settings.loadTag()" /></InlineNotice>
        <UButton v-else-if="settings.tagError.value" variant="link" :label="$t('common.tryAgain')" :disabled="settings.tagSaving.value" @click="settings.loadTag()" />
      </section>
    </div>
  </div>
</template>

<style>
.settings-page { width: min(100%, var(--page-width-standard)); margin-inline: auto; padding: 1rem 1.15rem var(--mobile-nav-clearance, 3rem); }
.settings-groups { display: grid; grid-template-columns: minmax(0, 1fr); }
.settings-page .settings-section { min-width: 0; border-top: 1px solid var(--line); padding-block: 1.25rem; }
.settings-page .settings-section h2 { margin: 0 0 .75rem; color: var(--text); font-size: 1.05rem; font-weight: 650; letter-spacing: -.02em; }
.settings-page .settings-row + .settings-row { border-top: 1px solid var(--line); }
@media (min-width: 1200px) { .settings-groups { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .5rem 2.5rem; align-items: start; } }
.settings-selectors { display: grid; gap: 0; }
.settings-entrances { display: grid; gap: .6rem; padding-bottom: .75rem; }
@media (min-width: 900px) { .settings-entrances { display: none; } }
</style>
