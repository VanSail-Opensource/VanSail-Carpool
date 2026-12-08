<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import { isBrowserExperience } from '@/utils/experience'
import { isTelegramWebAppDetected, notifyHaptic, supportsTelegramVersion, telegramFullscreenState } from '@/utils/telegram'
import {
  checkTelegramHomeScreenStatus,
  promptTelegramHomeScreen,
  subscribeTelegramHomeScreen,
  telegramActiveState,
  toggleTelegramFullscreen,
  type HomeScreenStatus,
} from '@/utils/telegramCapabilities'

const supported = computed(() => !isBrowserExperience() && isTelegramWebAppDetected() && supportsTelegramVersion('8.0'))
const fullscreen = telegramFullscreenState()
const homeStatus = shallowRef<HomeScreenStatus>('unsupported')
const adding = shallowRef(false)
const feedback = shallowRef<'added' | 'unknown' | 'failed' | null>(null)
const timers: ReturnType<typeof globalThis.setTimeout>[] = []
let unsubscribeHomeScreen: (() => void) | undefined
let disposed = false

function clearTimers(): void {
  while (timers.length) globalThis.clearTimeout(timers.pop())
}

async function refreshHomeStatus(): Promise<HomeScreenStatus> {
  const status = await checkTelegramHomeScreenStatus()
  if (disposed) return status
  homeStatus.value = status
  if (status === 'added') {
    adding.value = false
    feedback.value = 'added'
    clearTimers()
  }
  return status
}

onMounted(async () => {
  if (!supported.value) return
  unsubscribeHomeScreen = subscribeTelegramHomeScreen({
    onAdded: () => {
      if (disposed) return
      clearTimers()
      adding.value = false
      homeStatus.value = 'added'
      feedback.value = 'added'
      notifyHaptic('success')
    },
    onChecked: (status) => {
      if (disposed) return
      homeStatus.value = status
      if (status === 'added') {
        clearTimers()
        adding.value = false
        feedback.value = 'added'
      }
    },
  })
  await refreshHomeStatus()
})

watch(telegramActiveState, (active) => {
  if (active && adding.value) {
    void refreshHomeStatus()
  }
})

onScopeDispose(() => {
  disposed = true
  clearTimers()
  unsubscribeHomeScreen?.()
  unsubscribeHomeScreen = undefined
})

function onToggleFullscreen(): void {
  toggleTelegramFullscreen()
}

function onAddHomeScreen(): void {
  clearTimers()
  feedback.value = null
  if (!promptTelegramHomeScreen()) {
    adding.value = false
    feedback.value = 'failed'
    notifyHaptic('warning')
    return
  }
  adding.value = true
  timers.push(globalThis.setTimeout(() => {
    void refreshHomeStatus()
  }, 1500))
  timers.push(globalThis.setTimeout(() => {
    void refreshHomeStatus().then((status) => {
      if (disposed || !adding.value) return
      adding.value = false
      if (status === 'unknown') feedback.value = 'unknown'
    })
  }, 4000))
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
        <p v-if="feedback === 'added'" class="settings-row__status settings-row__status--ok" role="status">{{ $t('settings.telegram.homeScreenAdded') }}</p>
        <p v-else-if="feedback === 'unknown'" class="settings-row__status" role="status">{{ $t('settings.telegram.homeScreenPendingHint') }}</p>
        <p v-else-if="feedback === 'failed'" class="settings-row__status settings-row__status--warn" role="status">{{ $t('settings.telegram.homeScreenUnavailable') }}</p>
      </div>
      <UBadge v-if="homeStatus === 'added'" color="success" variant="soft" :label="$t('settings.telegram.added')" />
      <UButton
        v-else
        color="primary"
        variant="soft"
        size="sm"
        icon="i-ph-device-mobile"
        :loading="adding"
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
.settings-row__status { margin-top: 0.35rem; font-size: 0.76rem; color: var(--text-muted); }
.settings-row__status--ok { color: var(--success); }
.settings-row__status--warn { color: var(--warning); }
</style>
