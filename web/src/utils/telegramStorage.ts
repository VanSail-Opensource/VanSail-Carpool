import { isBrowserExperience } from './experience'

function deviceStorage(): TelegramDeviceStorage | undefined {
  if (isBrowserExperience()) return undefined
  const app = window.Telegram?.WebApp
  if (!app?.DeviceStorage) return undefined
  try {
    if (typeof app.isVersionAtLeast === 'function' && !app.isVersionAtLeast('9.0')) return undefined
  } catch {
    return undefined
  }
  return app.DeviceStorage
}

export function readPreferenceStorage(key: string): string | null {
  try {
    return globalThis.localStorage?.getItem(key) ?? null
  } catch {
    return null
  }
}

export function writePreferenceStorage(key: string, value: string): void {
  try {
    globalThis.localStorage?.setItem(key, value)
  } catch {
    // Preference remains active in memory when WebView storage is blocked.
  }
  const storage = deviceStorage()
  if (storage) {
    try { storage.setItem(key, value) } catch { /* Ignore host storage rejections. */ }
  }
}

export function removePreferenceStorage(key: string): void {
  try {
    globalThis.localStorage?.removeItem(key)
  } catch {
    // Ignore restricted WebView storage errors.
  }
  const storage = deviceStorage()
  if (storage) {
    try { storage.removeItem(key) } catch { /* Ignore host storage rejections. */ }
  }
}

export function hydratePreferenceFromDevice(key: string, onValue: (value: string) => void): void {
  if (readPreferenceStorage(key) !== null) return
  const storage = deviceStorage()
  if (!storage) return
  try {
    storage.getItem(key, (error, value) => {
      if (error || !value) return
      try {
        globalThis.localStorage?.setItem(key, value)
      } catch {
        // Ignore storage write errors during async hydration.
      }
      onValue(value)
    })
  } catch {
    // Ignore host storage rejections.
  }
}
