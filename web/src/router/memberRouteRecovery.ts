import { readonly, shallowRef } from 'vue'
import { isNavigationFailure, NavigationFailureType, type Router } from 'vue-router'
import { beginRouteRecovery, completeRouteRecovery, isRouteChunkError, pendingRouteRecoveryPath } from './recovery'

export function installMemberRouteRecovery(router: Router) {
  const target = shallowRef<string | null>(null)
  const retrying = shallowRef(false)
  const canReload = shallowRef(false)
  let requested = ''
  let chunkError = false

  router.beforeEach(to => { requested = to.fullPath })
  router.onError((error, to) => {
    // A slower import from an abandoned tab must not cover the latest selection.
    if (requested !== to.fullPath) return
    if (target.value !== to.fullPath) canReload.value = false
    target.value = to.fullPath
    chunkError = isRouteChunkError(error)
  })
  router.afterEach((to, _from, failure) => {
    if (failure && !isNavigationFailure(failure, NavigationFailureType.duplicated)) return
    requested = to.fullPath
    target.value = null
    canReload.value = false
    const restored = pendingRouteRecoveryPath('member')
    if (restored) completeRouteRecovery(restored, 'member')
  })

  async function retry(): Promise<void> {
    const path = target.value
    if (!path || retrying.value) return
    retrying.value = true
    try {
      await router.push(path)
    } catch {
      if (target.value === path && requested === path) canReload.value = chunkError && navigator.onLine !== false
    } finally {
      retrying.value = false
    }
  }

  // Only an explicit user action can replace a Telegram WebView document.
  function reload(): void {
    const path = target.value
    if (!path || !canReload.value || navigator.onLine === false) return
    if (pendingRouteRecoveryPath('member') !== path && !beginRouteRecovery(path, 'member')) {
      canReload.value = false
      return
    }
    try { window.location.reload() }
    catch { completeRouteRecovery(path, 'member') }
  }

  return { target: readonly(target), retrying: readonly(retrying), canReload: readonly(canReload), retry, reload }
}
