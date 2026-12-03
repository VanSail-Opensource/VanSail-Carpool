import { computed, onScopeDispose, shallowRef } from 'vue'
import { defineStore } from 'pinia'

import { api, ApiError } from '@/api/client'
import { registerMemberExpiryHandler } from '@/api/http'
import { setCacheSession } from '@/api/cache/session'
import { preloadSession, stopSessionPreload } from '@/api/cache/preload'
import { preloadMemberViews, stopMemberViewPreload } from '@/router/memberViews'
import type { Session } from '@/api/types'
import { localizedError, t } from '@/i18n'
import { isBrowserExperience } from '@/utils/experience'

export type SessionStatus = 'idle' | 'loading' | 'ready' | 'error'

export const useSessionStore = defineStore('session', () => {
  const session = shallowRef<Session | null>(null)
  const status = shallowRef<SessionStatus>('idle')
  const error = shallowRef<string | null>(null)
  const errorCode = shallowRef<string | null>(null)
  let revision = 0
  let pending: Promise<void> | null = null
  let lastRecovery: { userID: string; started: number } | undefined

  const user = computed(() => session.value?.user ?? null)
  const isAuthenticated = computed(() => session.value !== null)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const onboardingComplete = computed(() => user.value?.onboardingState === 'complete')

  function bootstrap(force = false, hostReady?: Promise<unknown>): Promise<void> {
    if (!force && pending) return pending
    if (!force && status.value === 'ready') return Promise.resolve()
    const current = ++revision
    status.value = 'loading'
    error.value = null
    errorCode.value = null
    pending = loadSession(current, hostReady)
    return pending
  }

  async function loadSession(current: number, hostReady?: Promise<unknown>): Promise<void> {
    try {
      let next: Session
      try {
        next = await api.getMe()
      } catch (caught) {
        if (current !== revision) return
        if (!(caught instanceof ApiError) || caught.status !== 401) throw caught
        if (isBrowserExperience()) throw caught
        if (hostReady) await hostReady
        if (current !== revision) return
        const { getTelegramInitData, isTelegramWebAppDetected } = await import('@/utils/telegram')
        const initData = await getTelegramInitData()
        if (current !== revision) return
        if (!initData) {
          throw new Error(isTelegramWebAppDetected() ? t('auth.telegramLoading') : t('auth.openInTelegram'), { cause: caught })
        }
        next = await api.authTelegram(initData)
      }
      // Do not publish the verified member or start optional preloads before
      // the host has been initialized, even when the cookie probe was faster.
      if (hostReady) await hostReady
      if (current === revision) updateSession(next)
    } catch (caught) {
      if (hostReady) {
        try { await hostReady } catch { return } // Bootstrap handles fatal SDK errors.
      }
      if (current !== revision) return
      stopSessionPreload()
      stopMemberViewPreload()
      setCacheSession(null)
      session.value = null
      status.value = 'error'
      error.value = localizedError(caught, 'auth.authenticationFailed')
      errorCode.value = caught instanceof ApiError ? caught.code : null
    } finally {
      if (current === revision) pending = null
    }
  }

  function updateSession(next: Session): void {
    revision += 1
    pending = null
    const changed = setCacheSession(`${isBrowserExperience() ? 'browser' : 'miniapp'}:${next.user.id}:${next.user.role}:${next.user.onboardingState}:${next.captcha?.required === true}`)
    session.value = next
    status.value = 'ready'
    error.value = null
    errorCode.value = null
    if (next.captcha?.required) { stopSessionPreload(); stopMemberViewPreload() }
    else if (changed && !isBrowserExperience()) {
      preloadSession(next)
      if (next.user.onboardingState === 'complete') preloadMemberViews()
      else stopMemberViewPreload()
    }
  }

  function clear(): void {
    revision += 1
    pending = null
    globalThis.dispatchEvent(new Event('txc:session-cleared'))
    stopSessionPreload()
    stopMemberViewPreload()
    setCacheSession(null)
    session.value = null
    status.value = 'idle'
    error.value = null
    errorCode.value = null
  }

  if (!isBrowserExperience()) {
    const unregister = registerMemberExpiryHandler(cause => {
      const userID = user.value?.id
      if (!userID || status.value !== 'ready') return
      const now = Date.now()
      const repeated = lastRecovery?.userID === userID && now - lastRecovery.started < 60_000
      // Retire all outstanding reads before probing the cookie or exchanging
      // Telegram launch data. The remounted view issues its own fresh reads.
      clear()
      if (repeated) {
        status.value = 'error'
        error.value = localizedError(cause, 'auth.authenticationFailed')
        errorCode.value = cause.code
        return
      }
      lastRecovery = { userID, started: now }
      void bootstrap()
    })
    onScopeDispose(unregister)
  }

  return {
    session,
    status,
    error,
    errorCode,
    user,
    isAuthenticated,
    isAdmin,
    onboardingComplete,
    bootstrap,
    updateSession,
    clear,
  }
})
