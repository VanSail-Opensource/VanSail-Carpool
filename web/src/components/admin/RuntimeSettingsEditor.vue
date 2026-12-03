<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import type { AdminSetting } from '@/api/types'
import SwitchField from '@/components/common/SwitchField.vue'
import { useI18n } from '@/i18n'

const props = defineProps<{ settings: readonly AdminSetting[]; draft: Readonly<Record<string, string>> }>()
const selected = defineModel<string>('category', { default: '' })
const emit = defineEmits<{ field: [key: string, value: string]; save: [] }>()
const { t } = useI18n()
const search = shallowRef('')
const term = computed(() => search.value.trim().toLowerCase())
const grouped = computed(() => {
  const groups = new Map<string, AdminSetting[]>()
  for (const item of props.settings) {
    if (!groups.has(item.category)) groups.set(item.category, [])
    groups.get(item.category)!.push(item)
  }
  return groups
})
const categories = computed(() => [...new Set([...grouped.value.keys(), 'emby'])].map(value => ({ value, label: categoryLabel(value) })))
const category = computed({
  get: () => categories.value.some(item => item.value === selected.value) ? selected.value : categories.value[0]?.value ?? 'emby',
  set: (value: string) => { selected.value = value },
})
const matches = (value: string) => value.toLowerCase().includes(term.value)
const visibleGroups = computed(() => Array.from(grouped.value, ([group, fields]) => {
  const visible = term.value
    ? fields.filter(item => matches(group) || matches(categoryLabel(group)) || matches(item.key) || matches(settingLabel(item)))
    : group === category.value ? fields : []
  return [group, visible] as const
}).filter(([, fields]) => fields.length))
const showConnection = computed(() => term.value
  ? ['emby.base_url', 'emby.api_token', t('adminEmbyConnection.title'), t('adminSettings.settingLabels.emby_base_url'), t('adminSettings.settingLabels.emby_api_token')].some(matches)
  : category.value === 'emby')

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
</script>

<template>
  <div class="runtime-editor">
    <UInput v-model="search" class="runtime-editor__search" type="search" icon="i-ph-magnifying-glass" :aria-label="t('adminSettings.findField')" :placeholder="t('adminSettings.findField')" @keydown.esc="search = ''" />
    <div class="settings-layout" :class="{ 'settings-layout--search': term }">
      <nav v-if="!term" class="settings-categories" :aria-label="t('adminWorkspace.configuration')">
        <h3>{{ t('adminWorkspace.configuration') }}</h3>
        <div class="settings-categories__list">
          <UButton v-for="item in categories" :key="item.value" color="neutral" variant="ghost" :aria-pressed="category === item.value" :label="item.label" @click="category = item.value" />
        </div>
        <USelect v-model="category" class="settings-categories__select" :items="categories" :aria-label="t('adminWorkspace.configuration')" />
      </nav>
      <form id="admin-runtime-settings" class="settings-workspace" @submit.prevent="emit('save')">
        <div v-show="showConnection"><slot /></div>
        <p v-if="term && !visibleGroups.length && !showConnection" role="status">{{ t('adminSettings.noFields') }}</p>
        <fieldset v-for="[group, fields] in visibleGroups" :key="group" class="settings-workspace__fields">
          <legend>{{ categoryLabel(String(group)) }}</legend>
          <UFormField v-for="setting in fields" :key="setting.key" :name="setting.key" :label="settingLabel(setting)" :description="isSensitive(setting) ? t('adminSettings.secretHint') : settingHelp(setting)" :hint="setting.configured ? t('common.configured') : undefined">
            <SwitchField v-if="isBoolean(setting)" :id="`setting-${setting.key}`" :model-value="draft[setting.key] === 'true'" :label="t('common.enabled')" @update:model-value="emit('field', setting.key, String($event))" />
            <UInput v-else :model-value="draft[setting.key]" @update:model-value="emit('field', setting.key, String($event))" :id="`setting-${setting.key}-input`" class="w-full" :name="setting.key" :aria-label="settingLabel(setting)" :icon="isSensitive(setting) ? 'i-ph-key' : undefined" :type="isSensitive(setting) ? 'password' : 'text'" :placeholder="isSensitive(setting) && setting.configured ? t('adminSettings.keepSecret') : ''" :autocomplete="isSensitive(setting) ? 'new-password' : 'off'" />
          </UFormField>
        </fieldset>
      </form>
    </div>
  </div>
</template>

<style scoped>
.runtime-editor { display: grid; gap: 1.1rem; }
.runtime-editor__search { width: min(100%, 32rem); }
.runtime-editor .settings-layout--search { grid-template-columns: minmax(0, 1fr); }
.settings-workspace__fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.35rem; border: 0; padding: 1.25rem 0; margin: 0; }
.settings-workspace__fields legend { color: var(--text-muted); font-size: .8rem; padding: 0; }
@media (min-width: 1100px) { .settings-workspace__fields { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
