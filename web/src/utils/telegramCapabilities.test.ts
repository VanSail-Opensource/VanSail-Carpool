import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  checkTelegramHomeScreenStatus,
  normalizeHomeScreenStatus,
  promptTelegramHomeScreen,
  subscribeTelegramHomeScreen,
} from './telegramCapabilities'

function setMockWebApp(webApp: Record<string, unknown> | undefined): void {
  Object.defineProperty(window, 'Telegram', {
    configurable: true,
    value: webApp ? { WebApp: webApp } : undefined,
  })
}

afterEach(() => {
  vi.useRealTimers()
  setMockWebApp(undefined)
})

describe('telegramCapabilities home screen shortcut', () => {
  it('normalizes direct status strings and event payloads safely', () => {
    expect(normalizeHomeScreenStatus('added')).toBe('added')
    expect(normalizeHomeScreenStatus('missed')).toBe('missed')
    expect(normalizeHomeScreenStatus('unknown')).toBe('unknown')
    expect(normalizeHomeScreenStatus({ status: 'added' })).toBe('added')
    expect(normalizeHomeScreenStatus({ status: 'invalid' })).toBe('unsupported')
    expect(normalizeHomeScreenStatus(undefined)).toBe('unsupported')
  })

  it('resolves unsupported when checkHomeScreenStatus times out on unresponsive hosts', async () => {
    vi.useFakeTimers()
    setMockWebApp({
      version: '8.0',
      isVersionAtLeast: () => true,
      checkHomeScreenStatus: vi.fn(),
    })
    const pending = checkTelegramHomeScreenStatus(500)
    await vi.advanceTimersByTimeAsync(500)
    await expect(pending).resolves.toBe('unsupported')
  })

  it('subscribes to homeScreenAdded and homeScreenChecked and detaches cleanly', () => {
    const listeners = new Map<string, (...args: unknown[]) => void>()
    const onEvent = vi.fn((name: string, fn: (...args: unknown[]) => void) => { listeners.set(name, fn) })
    const offEvent = vi.fn((name: string) => { listeners.delete(name) })
    const addToHomeScreen = vi.fn()
    setMockWebApp({ version: '8.0', isVersionAtLeast: () => true, onEvent, offEvent, addToHomeScreen })

    const onAdded = vi.fn()
    const onChecked = vi.fn()
    const stop = subscribeTelegramHomeScreen({ onAdded, onChecked })

    listeners.get('homeScreenChecked')?.({ status: 'missed' })
    listeners.get('homeScreenAdded')?.()
    expect(onChecked).toHaveBeenCalledWith('missed')
    expect(onAdded).toHaveBeenCalledOnce()
    expect(promptTelegramHomeScreen()).toBe(true)
    expect(addToHomeScreen).toHaveBeenCalledOnce()

    stop()
    expect(offEvent).toHaveBeenCalledWith('homeScreenAdded', expect.any(Function))
    expect(offEvent).toHaveBeenCalledWith('homeScreenChecked', expect.any(Function))
  })
})
