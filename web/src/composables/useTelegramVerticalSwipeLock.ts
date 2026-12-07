import { onScopeDispose, watch, type Ref } from 'vue'
import { isBrowserExperience } from '@/utils/experience'
import { getTelegramWebApp, supportsTelegramVersion, tryTelegramCall } from '@/utils/telegram'

let activeLocks = 0

function acquireLock(): void {
  if (isBrowserExperience()) return
  activeLocks += 1
  if (activeLocks !== 1) return
  const app = getTelegramWebApp()
  if (app?.disableVerticalSwipes && supportsTelegramVersion('7.7')) {
    tryTelegramCall(() => app.disableVerticalSwipes?.())
  }
}

function releaseLock(): void {
  if (isBrowserExperience() || activeLocks <= 0) return
  activeLocks -= 1
  if (activeLocks !== 0) return
  const app = getTelegramWebApp()
  if (app?.enableVerticalSwipes && supportsTelegramVersion('7.7')) {
    tryTelegramCall(() => app.enableVerticalSwipes?.())
  }
}

export function useTelegramVerticalSwipeLock(locked: Readonly<Ref<boolean>>): void {
  if (isBrowserExperience()) return
  let held = false
  watch(locked, (next) => {
    if (next && !held) {
      held = true
      acquireLock()
    } else if (!next && held) {
      held = false
      releaseLock()
    }
  }, { immediate: true })

  onScopeDispose(() => {
    if (!held) return
    held = false
    releaseLock()
  })
}
