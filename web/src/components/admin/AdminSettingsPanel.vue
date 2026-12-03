<script setup lang="ts">
import { restoreRef } from '@/api/cache/restore'
import { computed, onMounted, onScopeDispose, reactive, shallowRef, useTemplateRef, watch } from 'vue'
import type { AdminSetting } from '@/api/types'
import type { ActivitySettings, ActivitySettingsWrite } from '@/api/features'
import { featuresApi } from '@/api/features'
import AdminEmbyConnection from '@/components/admin/AdminEmbyConnection.vue'
import AdminActivitySettings from '@/components/admin/activity/AdminActivitySettings.vue'
import AdminBillingAmountLimits from '@/components/admin/AdminBillingAmountLimits.vue'
import AdminPaymentProfiles from '@/components/admin/AdminPaymentProfiles.vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SwitchField from '@/components/common/SwitchField.vue'
import { useAdminSection } from '@/composables/useAdminSection'
import { localizedError, useI18n } from '@/i18n'
import { writeAdminSettings } from '@/utils/adminSettingWrites'
import { createLatestRequest } from '@/utils/latestRequest'
import AdminSectionState from './AdminSectionState.vue'
const { items, loading, busy, error, load, perform } = useAdminSection<AdminSetting>('settings')
const draft = reactive<Record<string, string>>({})
const saved = reactive({ visible: false, failed: false })
const activitySettings = shallowRef<ActivitySettings | null>(null)
const activityLatest = createLatestRequest()
let disposed = false
const activityLoading = shallowRef(true)
const activityBusy = shallowRef(false)
const activityError = shallowRef<string | null>(null)
const savingAll = shallowRef(false)
type ReadableSection = { loading: boolean; loaded: boolean; load: () => Promise<void> }
type Saveable = { save: () => Promise<boolean> }
type PaymentProfilesSaveable = ReadableSection & { saveAll: () => Promise<boolean> }
const embyConnectionRef = useTemplateRef<ReadableSection & Saveable>('embyConnection')
const embyConnectionKeys = new Set(['emby.base_url', 'emby.api_token'])
const activitySettingsRef = useTemplateRef<Saveable>('activitySettings')
const billingLimitsRef = useTemplateRef<ReadableSection & Saveable>('billingLimits')
const paymentProfilesRef = useTemplateRef<PaymentProfilesSaveable>('paymentProfiles')
const { t } = useI18n()
const workspace = shallowRef('runtime')
const selectedCategory = shallowRef('')
const tabs = computed(() => [{ value: 'runtime', label: t('adminNav.settings') }, { value: 'payments', label: t('adminPaymentProfiles.title') }, { value: 'activity', label: t('adminNav.activity') }])
const activitySettingKeys = new Set([
  'activity.timezone', 'activity.daily_reward_min_txb', 'activity.daily_reward_max_txb',
  'activity.group_message_threshold', 'activity.group_message_reward_txb',
])
const clearableSettingKeys = new Set(['telegram.payment_announcement_chat_id', 'captcha.turnstile.site_key', 'telegram.pm.group_chat_id'])
const legacyPaymentSetting = (key: string): boolean => key.startsWith('billing.ezpay.') || key.startsWith('billing.bepusdt.') || key.startsWith('billing.usdt.')
const grouped = computed(() => items.value.filter((item) => !embyConnectionKeys.has(item.key) && !item.key.startsWith('ip_lookup.') && !activitySettingKeys.has(item.key) && !legacyPaymentSetting(item.key)).reduce<Record<string, AdminSetting[]>>((groups, item) => {
  const category = item.category
  groups[category] ??= []
  groups[category].push(item)
  return groups
}, {}))
const categories = computed(() => [...new Set([...Object.keys(grouped.value), 'emby'])].map(value => ({ value, label: categoryLabel(value) })))
const category = computed({ get: () => selectedCategory.value || categories.value[0]?.value || '', set: value => { selectedCategory.value = value } })
const sectionsLoading = computed(() => loading.value
  || activityLoading.value
  || embyConnectionRef.value?.loading === true
  || billingLimitsRef.value?.loading === true
  || paymentProfilesRef.value?.loading === true)
const missingSections = computed(() => [
  { missing: Boolean(error.value), label: t('adminNav.settings'), retry: () => load() },
  { missing: !activitySettings.value, label: t('adminNav.activity'), retry: loadActivitySettings },
  { missing: embyConnectionRef.value?.loaded === false, label: categoryLabel('emby'), retry: () => embyConnectionRef.value?.load() },
  { missing: billingLimitsRef.value?.loaded === false, label: t('adminSettings.amountLimits.title'), retry: () => billingLimitsRef.value?.load() },
  { missing: paymentProfilesRef.value?.loaded === false, label: t('adminPaymentProfiles.title'), retry: () => paymentProfilesRef.value?.load() },
].filter(section => section.missing))
function retryMissing(): void { for (const section of missingSections.value) void section.retry() }
const saveBlocked = computed(() => sectionsLoading.value || missingSections.value.length > 0 || !embyConnectionRef.value || !billingLimitsRef.value || !paymentProfilesRef.value)
const saving = computed(() => savingAll.value || busy.value || activityBusy.value)
watch(items, (next, previous) => {
  for (const item of next) {
    const old = previous?.find(value => value.key === item.key)
    if (draft[item.key] === undefined || draft[item.key] === (old?.encrypted ? '' : old?.value)) {
      draft[item.key] = item.encrypted ? '' : item.value
    }
  }
}, { immediate: true })
function settingLabel(setting: AdminSetting): string {
  const key = `adminSettings.settingLabels.${setting.key.replace(/\./g, '_')}`
  const translated = t(key)
  if (translated !== key) return translated
  return setting.key
}
function categoryLabel(category: string): string {
  const key = `adminSettings.categories.${category.toLowerCase()}`
  const translated = t(key)
  return translated === key ? category : translated
}
function settingHelp(setting: AdminSetting): string {
  const key = `adminSettings.settingHints.${setting.key.replace(/\./g, '_')}`
  const translated = t(key)
  return translated === key ? t('adminSettings.validated') : translated
}
function isSensitive(setting: AdminSetting): boolean {
  return setting.encrypted
}
function isBoolean(setting: AdminSetting): boolean {
  return !setting.encrypted && (
    setting.value === 'true'
    || setting.value === 'false'
    || /(^|[._])(enabled|active|visible|allow|require|disabled)$/.test(setting.key)
  )
}
function setBoolean(key: string, value: boolean): void {
  draft[key] = value ? 'true' : 'false'
}
async function saveSettings(): Promise<boolean> {
  if (disposed) return false
  const values = Object.entries(draft).filter(([key, value]) => {
    const configured = items.value.some(item => item.key === key && item.configured)
    return !embyConnectionKeys.has(key) && !activitySettingKeys.has(key) && !legacyPaymentSetting(key)
      && (value !== '' || (configured && clearableSettingKeys.has(key)))
  })
  const { api } = await import('@/api/client')
  const success = await perform(() => writeAdminSettings(values, (key, value) => {
    if (disposed) throw new Error('SETTINGS_SCOPE_DISPOSED')
    return api.updateAdminSetting(key, value)
  }))
  if (success) {
    for (const [key, value] of values) {
      if (items.value.some(item => item.key === key && item.encrypted) && draft[key] === value) draft[key] = ''
    }
  }
  return success
}
async function saveAll(): Promise<void> {
  if (disposed || saving.value || saveBlocked.value) return
  savingAll.value = true
  saved.visible = false
  saved.failed = false
  try {
    const results = await Promise.allSettled([
      embyConnectionRef.value?.save() ?? Promise.resolve(false),
      saveSettings(),
      activitySettings.value ? activitySettingsRef.value?.save() ?? Promise.resolve(false) : Promise.resolve(false),
      billingLimitsRef.value?.save() ?? Promise.resolve(false),
      paymentProfilesRef.value?.saveAll() ?? Promise.resolve(false),
    ])
    if (disposed) return
    saved.visible = results.every(result => result.status === 'fulfilled' && result.value === true)
    saved.failed = !saved.visible
  } finally {
    if (!disposed) savingAll.value = false
  }
}
async function loadActivitySettings(): Promise<void> {
  if (disposed || activityBusy.value) return
  const ticket = activityLatest.begin()
  activityLoading.value = !restoreRef('/api/v1/admin/activity-settings', activitySettings)
  activityError.value = null
  try {
    const next = await featuresApi.getAdminActivitySettings()
    if (activityLatest.isCurrent(ticket)) activitySettings.value = next
  } catch (caught) {
    if (activityLatest.isCurrent(ticket)) activityError.value = localizedError(caught, 'errors.adminLoad')
  } finally {
    if (activityLatest.isCurrent(ticket)) activityLoading.value = false
  }
}
async function saveActivitySettings(value: ActivitySettingsWrite): Promise<boolean> {
  if (disposed || activityBusy.value || activityLoading.value || !activitySettings.value) return false
  const ticket = activityLatest.begin()
  activityBusy.value = true
  activityError.value = null
  try {
    const next = await featuresApi.saveAdminActivitySettings(value)
    if (!activityLatest.isCurrent(ticket)) return false
    activitySettings.value = next
    return true
  } catch (caught) {
    if (activityLatest.isCurrent(ticket)) activityError.value = localizedError(caught, 'errors.adminAction')
    return false
  } finally {
    if (activityLatest.isCurrent(ticket)) activityBusy.value = false
  }
}
onMounted(() => void loadActivitySettings())
onScopeDispose(() => {
  disposed = true
  activityLatest.dispose()
  for (const key of Object.keys(draft)) delete draft[key]
})
</script>
<template>
  <section class="admin-panel">
    <div class="admin-panel__heading"><div><h2>{{ t('adminSettings.title') }}</h2><p>{{ t('adminSettings.copy') }}</p></div><UButton icon="i-ph-floppy-disk" :disabled="saving || saveBlocked" :loading="saving" :label="saving ? t('common.saving') : t('adminSettings.save')" type="submit" form="admin-runtime-settings" @click.prevent="saveAll" /></div>
    <UTabs v-model="workspace" :items="tabs" variant="link" :content="false" class="admin-workspace-tabs" />
    <InlineNotice v-if="!sectionsLoading && missingSections.length" tone="warning">
      {{ t('adminSettings.missingSections', { sections: missingSections.map(item => item.label).join(t('adminSettings.listSeparator')) }) }}
      <UButton variant="link" :label="t('common.tryAgain')" @click="retryMissing" />
    </InlineNotice>
    <InlineNotice v-if="saved.visible" tone="success" :title="t('adminSettings.saved')">{{ t('adminSettings.savedHint') }}</InlineNotice>
    <InlineNotice v-if="saved.failed" tone="warning">{{ t('adminSettings.partialSave') }}</InlineNotice>
    <section v-show="workspace === 'activity'" class="settings-activity"><AdminActivitySettings ref="activitySettings" :settings="activitySettings" :busy="activityBusy" :save="saveActivitySettings" /><InlineNotice v-if="activityError" tone="warning">{{ activityError }}</InlineNotice></section>
    <div v-show="workspace === 'payments'" class="settings-payment-workspace"><AdminBillingAmountLimits ref="billingLimits" /><AdminPaymentProfiles ref="paymentProfiles" /></div>
    <div v-show="workspace === 'runtime'">
      <AdminSectionState :loading="loading" :error="error" @retry="load()">
        <div class="settings-layout">
          <nav class="settings-categories" :aria-label="t('adminWorkspace.configuration')">
            <h3>{{ t('adminWorkspace.configuration') }}</h3>
            <div class="settings-categories__list">
              <UButton v-for="item in categories" :key="item.value" color="neutral" variant="ghost" :aria-pressed="category === item.value" :label="item.label" @click="category = item.value" />
            </div>
            <USelect v-model="category" class="settings-categories__select" :items="categories" :aria-label="t('adminWorkspace.configuration')" />
          </nav>
          <form id="admin-runtime-settings" class="settings-workspace" @submit.prevent="saveAll">
            <AdminEmbyConnection v-show="category === 'emby'" ref="embyConnection" />
            <fieldset v-for="(settings, group) in grouped" v-show="category === group" :key="group" class="settings-workspace__fields">
              <legend>{{ categoryLabel(String(group)) }}</legend>
              <UFormField v-for="setting in settings" :key="setting.key" :name="setting.key" :label="settingLabel(setting)" :description="isSensitive(setting) ? t('adminSettings.secretHint') : settingHelp(setting)" :hint="setting.configured ? t('common.configured') : undefined">
                <SwitchField v-if="isBoolean(setting)" :id="`setting-${setting.key}`" :model-value="draft[setting.key] === 'true'" :label="t('common.enabled')" @update:model-value="setBoolean(setting.key, $event)" />
                <UInput v-else v-model="draft[setting.key]" :id="`setting-${setting.key}-input`" class="w-full" :name="setting.key" :aria-label="settingLabel(setting)" :icon="isSensitive(setting) ? 'i-ph-key' : undefined" :type="isSensitive(setting) ? 'password' : 'text'" :placeholder="isSensitive(setting) && setting.configured ? t('adminSettings.keepSecret') : ''" :autocomplete="isSensitive(setting) ? 'new-password' : 'off'" />
              </UFormField>
            </fieldset>
          </form>
        </div>
      </AdminSectionState>
    </div>
  </section>
</template>
<style scoped>
.settings-workspace__fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.35rem; border: 0; padding: 1.25rem 0; margin: 0; }
.settings-workspace__fields legend { color: var(--text-muted); font-size: .8rem; padding: 0; }
.settings-payment-workspace, .settings-activity { display: grid; gap: 1.5rem; }
@media (min-width: 1100px) { .settings-workspace__fields { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
