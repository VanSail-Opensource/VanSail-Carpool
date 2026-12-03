// Keep navigation and optional preloading on the same Vite import identities.
export const catalogPages = {
  traffic: () => import('./PAYGPage.vue'),
  hourly: () => import('@/components/hourly/HourlyPage.vue'),
}

// Vite records attempted stylesheet preloads, even when an offline request fails.
// Restore failed application styles before retrying a pane's module in this document.
const failedStyles = new Set<HTMLLinkElement>()
if (typeof document !== 'undefined') document.addEventListener('error', event => {
  const link = event.target
  if (link instanceof HTMLLinkElement && link.rel === 'stylesheet'
    && link.href.startsWith(window.location.origin + '/assets/')) failedStyles.add(link)
}, true)
const repairs = new Map<string, Promise<void>>()
export function retryCatalogStyles(cause: unknown): Promise<void> {
  // Vite's CSS preload error identifies the stylesheet required by this pane.
  const path = cause instanceof Error && /^unable to preload css for (.+)$/i.exec(cause.message)?.[1]
  const required = path ? new URL(path, document.baseURI).href : undefined
  for (const link of failedStyles) {
    failedStyles.delete(link)
    if (!link.isConnected || link.sheet || repairs.has(link.href)) continue
    const href = link.href
    const request = new Promise<void>((resolve, reject) => {
      const replacement = link.cloneNode(false) as HTMLLinkElement
      replacement.addEventListener('load', () => resolve(), { once: true })
      replacement.addEventListener('error', () => reject(cause), { once: true })
      link.replaceWith(replacement)
    }).finally(() => { repairs.delete(href) })
    repairs.set(href, request)
    // Other panes may have failed at the same time. Their repairs are best effort.
    void request.catch(() => undefined)
  }
  return (required && repairs.get(required)) || Promise.resolve()
}

export async function preloadCatalogPages(): Promise<void> {
  const connection = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }).connection
  if (connection?.saveData || ['slow-2g', '2g'].includes(connection?.effectiveType ?? '') || document.hidden) return
  // Individual failures are contained; foreground mounting keeps its existing
  // chunk-loading/recovery UI and can retry normally.
  await Promise.allSettled([catalogPages.traffic(), catalogPages.hourly()])
}
