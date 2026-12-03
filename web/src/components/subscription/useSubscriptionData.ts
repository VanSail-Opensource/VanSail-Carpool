import { computed, nextTick, onMounted, onScopeDispose, readonly, shallowRef, watch } from 'vue'
import { localizedError } from '@/i18n'
import { createLatestRequest } from '@/utils/latestRequest'
import { restoreRef } from '@/api/cache/restore'
import { cacheIdentityGeneration, hasCacheSession } from '@/api/cache/session'

// Only explicitly opted-in display data can restore a short-lived session snapshot.
// Credentials and connection scans retain their live-only policy.
export function useSubscriptionData<T>(fetcher: (signal: AbortSignal) => Promise<T>, interval = 60_000, errorKey = 'subscription.loadFailed', nextInterval?: (value: T | null) => number, cachePath?: string, retainAfterError?: (previous: T, cause: unknown) => T | null) {
  const value = shallowRef<T | null>(null)
  if (cachePath) restoreRef(cachePath, value, {}, 60_000)
  const loading = shallowRef(value.value == null)
  const liveReady = shallowRef(false)
  const refreshing = shallowRef(false)
  const error = shallowRef<string | null>(null)
  const latest = createLatestRequest()
  let controller: AbortController | undefined
  let timer: ReturnType<typeof setTimeout> | undefined
  let disposed = false
  let mounted = false
  let identityReady = true

  function schedule(): void {
    if (timer) clearTimeout(timer)
    if (!disposed && !document.hidden) timer = setTimeout(() => void refresh(), Math.max(1000, nextInterval ? nextInterval(value.value as T | null) : interval))
  }

  async function refresh(clear = false): Promise<void> {
    if (disposed || !identityReady) return
    if (timer) clearTimeout(timer)
    controller?.abort()
    const token = latest.begin()
    if (clear) { value.value = null; liveReady.value = false }
    loading.value = value.value == null
    error.value = null
    if (document.hidden) { refreshing.value = false; return }
    controller = new AbortController()
    const signal = controller.signal
    const identity = cacheIdentityGeneration()
    refreshing.value = true
    try {
      const result = await fetcher(signal)
      if (latest.isCurrent(token) && !disposed && identity === cacheIdentityGeneration()) { value.value = result; liveReady.value = true }
    } catch (caught) {
      if (latest.isCurrent(token) && !signal.aborted && !disposed && identity === cacheIdentityGeneration()) {
        if (value.value !== null && retainAfterError) value.value = retainAfterError(value.value, caught)
        error.value = localizedError(caught, errorKey)
        liveReady.value = false
      }
    } finally {
      if (latest.isCurrent(token) && !disposed && identity === cacheIdentityGeneration()) {
        loading.value = false
        refreshing.value = false
        schedule()
      }
    }
  }

  function visibilityChanged(): void {
    if (document.hidden) { if (timer) clearTimeout(timer); controller?.abort(); latest.begin(); refreshing.value = false }
    else void refresh()
  }
  function focused(): void { if (!document.hidden && !refreshing.value) void refresh() }

  watch(cacheIdentityGeneration, identity => {
    identityReady = false
    latest.invalidate()
    controller?.abort()
    controller = undefined
    if (timer) clearTimeout(timer)
    timer = undefined
    liveReady.value = false
    value.value = null
    error.value = null
    loading.value = true
    refreshing.value = false
    // Let the session write schedule its render before waiting for view disposal.
    void Promise.resolve().then(async () => {
      await nextTick()
      if (disposed || identity !== cacheIdentityGeneration() || !hasCacheSession()) return
      identityReady = true
      if (mounted && !document.hidden) void refresh()
    })
  }, { flush: 'sync' })

  onMounted(() => {
    mounted = true
    document.addEventListener('visibilitychange', visibilityChanged)
    window.addEventListener('focus', focused)
    void refresh()
  })
  onScopeDispose(() => {
    disposed = true
    latest.dispose()
    controller?.abort()
    if (timer) clearTimeout(timer)
    document.removeEventListener('visibilitychange', visibilityChanged)
    window.removeEventListener('focus', focused)
    value.value = null
    liveReady.value = false
  })
  return { value: readonly(value), loading: readonly(loading), refreshing: readonly(refreshing), liveReady: readonly(liveReady), error: readonly(error), hasData: computed(() => value.value != null), refresh }
}
