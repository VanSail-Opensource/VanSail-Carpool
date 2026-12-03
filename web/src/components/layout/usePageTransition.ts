import { onScopeDispose, shallowRef } from 'vue'
import type { NavigationMenuItem } from '@nuxt/ui'
import type { Router } from 'vue-router'

function navigationPaths(items: NavigationMenuItem[]): string[] {
  return items.flatMap((item) => [
    ...(typeof item.to === 'string' ? [item.to] : []),
    ...navigationPaths(item.children ?? []),
  ])
}

function navigationPath(path: string): string {
  return path.startsWith('/admin/users/') ? '/admin/users' : path
}

/** Determine direction without delaying navigation on animation callbacks. */
export function usePageTransition(router: Router, items: () => NavigationMenuItem[]) {
  const direction = shallowRef<'forward' | 'backward'>('forward')

  const removeGuard = router.beforeResolve((to, from) => {
    if (
      to.path === from.path
      || to.meta.immersive
      || from.meta.immersive
    ) {
      return
    }

    const paths = navigationPaths(items())
    const fromRank = paths.indexOf(navigationPath(from.path))
    const toRank = paths.indexOf(navigationPath(to.path))

    // Unknown/detail routes have no stable tab rank. Keep the default forward
    // direction instead of deriving a direction from index -1.
    direction.value = fromRank >= 0 && toRank >= 0 && toRank < fromRank
      ? 'backward'
      : 'forward'
  })

  onScopeDispose(removeGuard)
  return direction
}
