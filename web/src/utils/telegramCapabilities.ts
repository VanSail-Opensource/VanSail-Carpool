import { readonly, shallowRef } from 'vue'
import { isBrowserExperience } from './experience'
import { getTelegramWebApp, supportsTelegramVersion, tryTelegramCall } from './telegram'

export type HomeScreenStatus = 'unsupported' | 'unknown' | 'added' | 'missed'

const activeRef = shallowRef(true)

export function syncTelegramActiveState(active: boolean): void {
  activeRef.value = active
}

export const telegramActiveState = readonly(activeRef)

export function hideTelegramKeyboard(): boolean {
  if (isBrowserExperience()) return false
  const app = getTelegramWebApp()
  if (!app?.hideKeyboard || !supportsTelegramVersion('9.1')) return false
  return tryTelegramCall(() => app.hideKeyboard?.())
}

export function downloadTelegramFile(url: string, fileName: string, onResult?: (accepted: boolean) => void): boolean {
  if (isBrowserExperience() || !url || !fileName) return false
  const app = getTelegramWebApp()
  if (!app?.downloadFile || !supportsTelegramVersion('8.0')) return false
  return tryTelegramCall(() => app.downloadFile?.({ url, file_name: fileName }, onResult))
}

export function checkTelegramHomeScreenStatus(): Promise<HomeScreenStatus> {
  if (isBrowserExperience()) return Promise.resolve('unsupported')
  const app = getTelegramWebApp()
  if (!app?.checkHomeScreenStatus || !supportsTelegramVersion('8.0')) return Promise.resolve('unsupported')
  return new Promise<HomeScreenStatus>((resolve) => {
    let settled = false
    const finish = (status: HomeScreenStatus) => {
      if (settled) return
      settled = true
      resolve(status)
    }
    const timer = window.setTimeout(() => finish('unknown'), 2000)
    const ok = tryTelegramCall(() => {
      app.checkHomeScreenStatus?.((status) => {
        window.clearTimeout(timer)
        finish(status)
      })
    })
    if (!ok) {
      window.clearTimeout(timer)
      finish('unsupported')
    }
  })
}

export function promptTelegramHomeScreen(): boolean {
  if (isBrowserExperience()) return false
  const app = getTelegramWebApp()
  if (!app?.addToHomeScreen || !supportsTelegramVersion('8.0')) return false
  return tryTelegramCall(() => app.addToHomeScreen?.())
}

export function toggleTelegramFullscreen(): boolean {
  if (isBrowserExperience()) return false
  const app = getTelegramWebApp()
  if (!app || !supportsTelegramVersion('8.0')) return false
  if (app.isFullscreen) {
    return Boolean(app.exitFullscreen && tryTelegramCall(() => app.exitFullscreen?.()))
  }
  return Boolean(app.requestFullscreen && tryTelegramCall(() => app.requestFullscreen?.()))
}

export function startTelegramOrientation(
  onChange: (reading: { alpha: number; beta: number; gamma: number }) => void,
  refreshRate = 60,
): () => void {
  if (isBrowserExperience()) return () => undefined
  const app = getTelegramWebApp()
  const sensor = app?.DeviceOrientation
  if (!app || !sensor || !supportsTelegramVersion('8.0')) return () => undefined

  const handleChange = () => {
    const current = getTelegramWebApp()?.DeviceOrientation
    if (!current) return
    onChange({
      alpha: typeof current.alpha === 'number' ? current.alpha : 0,
      beta: typeof current.beta === 'number' ? current.beta : 0,
      gamma: typeof current.gamma === 'number' ? current.gamma : 0,
    })
  }

  let active = true
  tryTelegramCall(() => app.onEvent?.('deviceOrientationChanged', handleChange))
  tryTelegramCall(() => sensor.start({ refresh_rate: refreshRate, need_absolute: false }))

  return () => {
    if (!active) return
    active = false
    tryTelegramCall(() => app.offEvent?.('deviceOrientationChanged', handleChange))
    tryTelegramCall(() => sensor.stop())
  }
}
