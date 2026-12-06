import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api } from '@/api/client'
import { ApiError, request } from '@/api/http'
import type { Session } from '@/api/types'
import { setCacheSession } from '@/api/cache/session'
import { setExperience } from '@/utils/experience'
import { useSessionStore } from './session'

vi.mock('@/api/cache/preload', () => ({ preloadSession: vi.fn(), stopSessionPreload: vi.fn() }))
vi.mock('@/router/memberViews', () => ({ preloadMemberViews: vi.fn(), stopMemberViewPreload: vi.fn() }))

const member: Session = { authenticated: true, user: {
  id: 'member-1', telegramId: '42', firstName: 'Member', lastName: '', telegramUsername: 'member', displayName: '@member',
  username: 'member', role: 'user', onboardingState: 'complete', groupJoined: true, channelJoined: true,
  policyAcceptedAt: '2026-11-12T00:00:00Z', agreementRevision: 1, recoveryReason: '',
  createdAt: '2026-11-12T00:00:00Z', updatedAt: '2026-11-12T00:00:00Z',
} }

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: Error) => void
  const promise = new Promise<T>((done, fail) => { resolve = done; reject = fail })
  return { promise, resolve, reject }
}

beforeEach(() => { setExperience('miniapp'); setActivePinia(createPinia()); setCacheSession(null) })
afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); setCacheSession(null) })

describe('session bootstrap identity boundaries', () => {
  it('retries temporary session storage failures without starting Telegram authentication', async () => {
    const getMe = vi.spyOn(api, 'getMe').mockRejectedValueOnce(new ApiError(503, { code: 'SESSION_UNAVAILABLE', message: 'Unavailable' })).mockResolvedValueOnce(member)
    const auth = vi.spyOn(api, 'authTelegram')
    const store = useSessionStore()
    await store.bootstrap()
    expect(store.status).toBe('error')
    expect(store.errorCode).toBe('SESSION_UNAVAILABLE')
    expect(auth).not.toHaveBeenCalled()
    await store.bootstrap(true)
    expect(getMe).toHaveBeenCalledTimes(2)
    expect(store.user?.id).toBe(member.user.id)
    expect(store.status).toBe('ready')
    expect(auth).not.toHaveBeenCalled()
  })

  it('makes every concurrent caller wait for the shared bootstrap', async () => {
    const response = deferred<Session>()
    const getMe = vi.spyOn(api, 'getMe').mockReturnValue(response.promise)
    const store = useSessionStore()
    const first = store.bootstrap()
    let secondFinished = false
    const second = store.bootstrap().then(() => { secondFinished = true })
    await Promise.resolve()
    expect(secondFinished).toBe(false)
    response.resolve(member)
    await Promise.all([first, second])
    expect(getMe).toHaveBeenCalledTimes(1)
    expect(store.user?.id).toBe('member-1')
  })

  it('cannot restore an identity after the session is cleared', async () => {
    const response = deferred<Session>()
    vi.spyOn(api, 'getMe').mockReturnValue(response.promise)
    const store = useSessionStore()
    const pending = store.bootstrap()
    store.clear()
    response.resolve(member)
    await pending
    expect(store.session).toBeNull()
    expect(store.status).toBe('idle')
  })

  it('ignores a superseded failure after a newer forced refresh succeeds', async () => {
    const response = deferred<Session>()
    vi.spyOn(api, 'getMe').mockReturnValueOnce(response.promise).mockResolvedValueOnce(member)
    const store = useSessionStore()
    const old = store.bootstrap()
    await store.bootstrap(true)
    response.reject(new Error('late connection failure'))
    await old
    expect(store.session).toEqual(member)
    expect(store.status).toBe('ready')
    expect(store.error).toBeNull()
  })

  it('preserves an explicitly refreshed session over an earlier bootstrap result', async () => {
    const response = deferred<Session>()
    vi.spyOn(api, 'getMe').mockReturnValue(response.promise)
    const store = useSessionStore()
    const pending = store.bootstrap()
    store.updateSession(member)
    response.resolve({ ...member, user: { ...member.user, onboardingState: 'agreement' } })
    await pending
    expect(store.onboardingComplete).toBe(true)
  })
})

describe('expired Telegram member reads', () => {
  const unauthorized = () => new Response(JSON.stringify({ code: 'REQUEST_SIGNATURE_REQUIRED', message: 'Expired' }), {
    status: 401, headers: { 'Content-Type': 'application/json' },
  })

  it('shares one bootstrap for concurrent failures and rejects replies for the retired owner', async () => {
    const session = deferred<Session>()
    const delayed = deferred<Response>()
    const getMe = vi.spyOn(api, 'getMe').mockReturnValue(session.promise)
    const fetch = vi.fn((url: string) => url === '/api/v1/catalog' ? delayed.promise : Promise.resolve(unauthorized()))
    vi.stubGlobal('fetch', fetch)
    const store = useSessionStore()
    store.updateSession(member)
    const retired = expect(request('/api/v1/catalog')).rejects.toMatchObject({ name: 'AbortError' })
    const first = request('/api/v1/payg')
    const second = request('/api/v1/me/preferences')
    await Promise.all([first, second].map(read => expect(read).rejects.toMatchObject({ status: 401 })))
    expect(getMe).toHaveBeenCalledOnce()
    expect(store.user).toBeNull()
    session.resolve({ ...member, user: { ...member.user, id: 'new-owner' } })
    await store.bootstrap()
    delayed.resolve(new Response('old owner data'))
    await retired
    expect(store.user?.id).toBe('new-owner')
    expect(fetch).toHaveBeenCalledTimes(3)
  })

  it('stops after a repeated rejection and lets the user explicitly retry', async () => {
    const getMe = vi.spyOn(api, 'getMe').mockResolvedValue(member)
    vi.stubGlobal('fetch', vi.fn(async () => unauthorized()))
    const store = useSessionStore()
    store.updateSession(member)
    await expect(request('/api/v1/payg')).rejects.toMatchObject({ status: 401 })
    await store.bootstrap()
    await expect(request('/api/v1/payg')).rejects.toMatchObject({ status: 401 })
    expect(getMe).toHaveBeenCalledOnce()
    expect(store.status).toBe('error')
    expect(store.user).toBeNull()
    await store.bootstrap(true)
    expect(store.status).toBe('ready')
    expect(getMe).toHaveBeenCalledTimes(2)
  })

  it('leaves transactions, authentication probes, public bearers and admin requests with their caller', async () => {
    const getMe = vi.spyOn(api, 'getMe')
    const fetch = vi.fn(async () => unauthorized())
    vi.stubGlobal('fetch', fetch)
    const store = useSessionStore()
    store.updateSession(member)
    const calls = [
      request('/api/v1/purchases', { method: 'POST', body: {} }),
      request('/api/v1/me'), request('/api/v1/auth/browser/session'),
      request('/api/v1/subscriptions/fixture/metadata'), request('/api/v1/admin/users'),
      request('/api/v1/payg', { headers: { Authorization: 'Bearer fixture' } }),
    ]
    await Promise.all(calls.map(call => expect(call).rejects.toMatchObject({ status: 401 })))
    expect(store.status).toBe('ready')
    expect(getMe).not.toHaveBeenCalled()
    expect(fetch).toHaveBeenCalledTimes(calls.length)
  })
})
