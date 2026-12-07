<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { isBrowserExperience } from '@/utils/experience'
import { isTelegramWebAppDetected, supportsTelegramVersion, telegramFullscreenState } from '@/utils/telegram'
import {
  checkTelegramHomeScreenStatus,
  promptTelegramHomeScreen,
  toggleTelegramFullscreen,
  type HomeScreenStatus,
} from '@/utils/telegramCapabilities'

const supported = computed(() => !isBrowserExperience() && isTelegramWebAppDetected() && supportsTelegramVersion('8.0'))
const fullscreen = telegramFullscreenState()
const homeStatus = shallowRef<HomeScreenStatus>('unsupported')

onMounted(async () => {
  if (!supported.value) return
  homeStatus.value = await checkTelegramHomeScreenStatus()
})

function onToggleFullscreen(): void {
  toggleTelegramFullscreen()
}

function onAddHomeScreen(): void {
  if (promptTelegramHomeScreen()) {
    globalThis.setTimeout(() => {
      void checkTelegramHomeScreenStatus().then((status) => { homeStatus.value = status })
    }, 600)
  }
}
</script>

<template>
  <section v-if="supported" class="settings-section">
    <h2>{{ $t('settings.telegram.title') }}</h2>
    <div class="settings-row">
      <div class="settings-row__copy">
        <strong>{{ $t('settings.telegram.fullscreen') }}</strong>
        <p>{{ $t('settings.telegram.fullscreenHint') }}</p>
      </div>
      <UButton
        color="neutral"
        variant="soft"
        size="sm"
        :icon="fullscreen ? 'i-ph-arrows-in-simple' : 'i-ph-arrows-out-simple'"
        :label="fullscreen ? $t('settings.telegram.exitFullscreen') : $t('settings.telegram.enterFullscreen')"
        data-haptic="action"
        @click="onToggleFullscreen"
      />
    </div>
    <div v-if="homeStatus !== 'unsupported'" class="settings-row">
      <div class="settings-row__copy">
        <strong>{{ $t('settings.telegram.homeScreen') }}</strong>
        <p>{{ $t('settings.telegram.homeScreenHint') }}</p>
      </div>
      <UBadge v-if="homeStatus === 'added'" color="success" variant="soft" :label="$t('settings.telegram.added')" />
      <UButton
        v-else
        color="primary"
        variant="soft"
        size="sm"
        icon="i-ph-device-mobile"
        :label="$t('settings.telegram.addToHomeScreen')"
        data-haptic="confirm"
        @click="onAddHomeScreen"
      />
    </div>
  </section>
</template>

<style scoped>
.settings-row { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.75rem; padding-block: 0.75rem; }
.settings-row__copy { min-width: 0; flex: 1 1 12rem; }
.settings-row__copy strong { display: block; font-size: 0.92rem; font-weight: 600; color: var(--text); }
.settings-row__copy p { margin: 0.2rem 0 0; font-size: 0.8rem; color: var(--text-muted); }
</style>
