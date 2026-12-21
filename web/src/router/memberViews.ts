// Secondary routes share their loader with optional idle preloading.
export const memberViews = {
  '/subscription': () => import('@/views/SubscriptionView.vue'),
  '/abuse-logs': () => import('@/views/AbuseLogsView.vue'),
  '/advanced': () => import('@/views/AdvancedHubView.vue'),
  '/advanced/diy': () => import('@/views/DIYView.vue'),
  '/advanced/fingerprint': () => import('@/views/AdvancedFingerprintView.vue'),
  '/advanced/eim-nat': () => import('@/views/AdvancedEimNatView.vue'),
  '/advanced/abuse-score': () => import('@/views/AdvancedAbuseScoreView.vue'),
  '/connections': () => import('@/views/ConnectionsView.vue'),
  '/affiliates': () => import('@/views/AffiliatesView.vue'),
  '/community': () => import('@/views/CommunityView.vue'),
  '/ai-assisted-control': () => import('@/views/KnowledgebaseView.vue'),
} as const

const warmViews = {
  ...memberViews,
  '/catalog': () => import('@/components/catalog/catalogPages').then(catalog => catalog.preloadCatalogPages()),
}
type MemberPath = keyof typeof warmViews
const loaded = new Set<MemberPath>()
const pending = new Map<MemberPath, Promise<void>>()
let generation = 0
let idle: number | undefined
let timer: ReturnType<typeof setTimeout> | undefined

function saveData(): boolean {
  const connection = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }).connection
  return connection?.saveData === true || ['slow-2g', '2g'].includes(connection?.effectiveType ?? '')
}

export function preloadMemberView(path: string): Promise<void> {
  if (!Object.prototype.hasOwnProperty.call(warmViews, path) || saveData()) return Promise.resolve()
  const key = path as MemberPath
  if (loaded.has(key)) return Promise.resolve()
  const existing = pending.get(key)
  if (existing) return existing
  const work = warmViews[key]().then(() => {
    loaded.add(key)
  }).catch(() => {
    // Foreground navigation retains its existing chunk recovery and retry UI.
  }).finally(() => { pending.delete(key) })
  pending.set(key, work)
  return work
}

export function stopMemberViewPreload(): void {
  generation++
  if (idle !== undefined) globalThis.cancelIdleCallback?.(idle)
  if (timer !== undefined) clearTimeout(timer)
  idle = undefined
  timer = undefined
}

export function preloadMemberViews(): void {
  stopMemberViewPreload()
  if (saveData()) return
  const current = generation
  // Settings/admin-access is deliberately absent: only member code is warmed.
  const queue: MemberPath[] = ['/catalog', '/subscription', '/ai-assisted-control', '/advanced', '/connections', '/affiliates', '/community']
  function schedule(): void {
    if (generation !== current || !queue.length) return
    const work = () => {
      if (generation !== current) return
      const paths = queue.splice(0, 2)
      void Promise.allSettled(paths.map(preloadMemberView)).then(schedule)
    }
    if (globalThis.requestIdleCallback) idle = globalThis.requestIdleCallback(work, { timeout: 1500 })
    else timer = setTimeout(work, 100)
  }
  schedule()
}
