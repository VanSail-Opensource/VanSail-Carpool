<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { en, zh_cn } from '@nuxt/ui/locale'
import { useI18n } from '@/i18n'
import { adminGroups } from './navigation'
import { type BrowserTheme, useBrowserTheme } from './theme'

const open = defineModel<boolean>('open', { default: false })
const search = shallowRef('')
const router = useRouter()
const { locale, setLocale, t } = useI18n()
const theme = useBrowserTheme()

function onKeydown(event: globalThis.KeyboardEvent): void {
  if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    open.value = !open.value
  }
}

onMounted(() => globalThis.addEventListener('keydown', onKeydown))
onScopeDispose(() => globalThis.removeEventListener('keydown', onKeydown))

watch(open, (visible) => {
  if (!visible) search.value = ''
})

function goToPath(path: string): void {
  open.value = false
  search.value = ''
  void router.push(path)
}

function goToSection(value: string): void {
  goToPath(`/admin/${value}`)
}

function chooseTheme(next: BrowserTheme): void {
  theme.setTheme(next)
  open.value = false
}

function chooseLocale(next: 'en' | 'zh-CN'): void {
  setLocale(next)
  open.value = false
}

const groups = computed(() => [
  ...adminGroups.map(group => ({
    id: group.labelKey,
    label: t(group.labelKey),
    items: [
      ...group.sections.map(section => ({
        id: section.value,
        label: t(section.labelKey),
        suffix: section.value,
        icon: section.icon,
        onSelect: () => goToSection(section.value),
      })),
      ...(group.labelKey === 'adminNav.system' ? [
        { id: 'settings-payments', label: t('adminPaymentProfiles.title'), suffix: 'settings?payments', icon: 'i-ph-currency-circle-dollar-bold', onSelect: () => goToPath('/admin/settings?settingsTab=payments') },
        { id: 'settings-onboarding', label: t('adminNav.onboarding'), suffix: 'settings?onboarding', icon: 'i-ph-user-plus-bold', onSelect: () => goToPath('/admin/settings?settingsTab=onboarding') },
        { id: 'settings-api', label: t('apiTokens.title'), suffix: 'settings?api-access', icon: 'i-ph-key-bold', onSelect: () => goToPath('/admin/settings?settingsTab=api-access') },
      ] : []),
    ],
  })),
  {
    id: 'browser-preferences',
    label: t('browser.commandPalette.preferences'),
    items: [
      ...(['system', 'light', 'dark'] as BrowserTheme[]).map(value => ({
        id: `theme-${value}`,
        label: t('browser.commandPalette.setTheme', { theme: t(`browser.theme.${value}`) }),
        icon: theme.preference.value === value ? 'i-ph-check' : 'i-ph-sun',
        active: theme.preference.value === value,
        onSelect: () => chooseTheme(value),
      })),
      {
        id: 'locale-en',
        label: t('browser.commandPalette.switchLocale', { locale: en.name }),
        icon: locale.value === 'en' ? 'i-ph-check' : 'i-ph-globe',
        active: locale.value === 'en',
        onSelect: () => chooseLocale('en'),
      },
      {
        id: 'locale-zh-CN',
        label: t('browser.commandPalette.switchLocale', { locale: zh_cn.name }),
        icon: locale.value === 'zh-CN' ? 'i-ph-check' : 'i-ph-globe',
        active: locale.value === 'zh-CN',
        onSelect: () => chooseLocale('zh-CN'),
      },
    ],
  },
])
</script>

<template>
  <UModal
    v-model:open="open"
    :title="t('browser.commandPalette.open')"
    :description="t('browser.commandPalette.shortcutHint')"
    :ui="{ content: 'tg-modal tg-modal--md overflow-hidden', header: 'sr-only', body: 'p-0 sm:p-0' }"
  >
    <template #body>
      <UCommandPalette
        v-model:search-term="search"
        :groups="groups"
        :fuse="{ resultLimit: 32 }"
        :placeholder="t('browser.commandPalette.placeholder')"
        :close="{ 'aria-label': t('common.close') }"
        class="browser-command-palette max-h-[min(32rem,75dvh)]"
        @update:open="open = $event"
      >
        <template #empty>
          <p class="py-6 text-sm text-muted">{{ t('browser.commandPalette.empty') }}</p>
        </template>
      </UCommandPalette>
    </template>
  </UModal>
</template>
