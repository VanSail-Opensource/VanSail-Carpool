type RecoveryScope = 'browser' | 'member'
const storageKeys = { browser: 'txc-route-recovery', member: 'txc-member-route-recovery' }

interface RouteRecoveryRecord {
  path: string
  attempts: number
  entry?: string
}

function localRoute(path: string): boolean {
  return path.startsWith('/') && !path.startsWith('//') && !path.includes('\\')
    && ![...path].some(character => character.charCodeAt(0) < 32 || character.charCodeAt(0) === 127)
}

function routeStorage(): Storage | undefined {
  try {
    return globalThis.sessionStorage
  } catch {
    return undefined
  }
}

function readRecord(scope: RecoveryScope): RouteRecoveryRecord | undefined {
  const storage = routeStorage()
  if (!storage) return undefined
  try {
    const parsed = JSON.parse(storage.getItem(storageKeys[scope]) ?? '') as Partial<RouteRecoveryRecord>
    if (typeof parsed.path !== 'string' || !localRoute(parsed.path) || typeof parsed.attempts !== 'number') return undefined
    if (scope === 'member' && parsed.entry !== window.location.pathname) return undefined
    return { path: parsed.path, attempts: parsed.attempts }
  } catch {
    return undefined
  }
}

export function pendingRouteRecoveryPath(scope: RecoveryScope = 'browser'): string | undefined {
  return readRecord(scope)?.path
}

export function beginRouteRecovery(path: string, scope: RecoveryScope = 'browser'): boolean {
  if (!localRoute(path)) return false
  const storage = routeStorage()
  if (!storage) return false
  const previous = readRecord(scope)
  if (previous?.path === path && previous.attempts >= 1) return false
  const record: RouteRecoveryRecord = {
    path,
    ...(scope === 'member' ? { entry: window.location.pathname } : {}),
    attempts: previous?.path === path ? previous.attempts + 1 : 1,
  }
  try {
    storage.setItem(storageKeys[scope], JSON.stringify(record))
    return true
  } catch {
    return false
  }
}

export function completeRouteRecovery(path: string, scope: RecoveryScope = 'browser'): void {
  const storage = routeStorage()
  if (!storage || readRecord(scope)?.path !== path) return
  try {
    storage.removeItem(storageKeys[scope])
  } catch {
    // Storage can be unavailable in restricted WebViews.
  }
}

export function isRouteChunkError(error: unknown): boolean {
  const message = error instanceof Error ? error.message : String(error)
  return /chunkloaderror|loading chunk|dynamically imported module|importing a module script failed|failed to fetch dynamically imported module|unable to preload css|error loading dynamically imported module|failed to load module script/i.test(message)
}
