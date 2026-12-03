import { readonly, shallowRef } from 'vue'
import type { Router } from 'vue-router'
import { beginRouteRecovery, completeRouteRecovery, isRouteChunkError, pendingRouteRecoveryPath } from './recovery'

export function installMemberRouteRecovery(router: Router) {
  const target = shallowRef<string | null>(null)

  function reload(): void {
    try { window.location.reload() }
    catch { /* Restricted hosts keep the in-page recovery controls. */ }
  }

  router.onError((error, to) => {
    target.value = to.fullPath
    if (isRouteChunkError(error) && beginRouteRecovery(to.fullPath, 'member')) reload()
  })
  router.afterEach((_to, _from, failure) => {
    if (failure) return
    target.value = null
    const restored = pendingRouteRecoveryPath('member')
    if (restored) completeRouteRecovery(restored, 'member')
  })

  async function retry(): Promise<void> {
    if (!target.value) return
    if (pendingRouteRecoveryPath('member') === target.value || beginRouteRecovery(target.value, 'member')) {
      reload()
      return
    }
    // Storage can be read-only. Keep the current document and the target in memory.
    await router.replace(target.value).catch(() => undefined)
  }

  return { target: readonly(target), retry }
}
