import type { SquadProfile } from '@/api/types'
import { profileTypeMeta } from '@/components/squad-profile/profile'
import type { CatalogFilterOption, CatalogProfileFilter } from './CatalogFilterBar.vue'

export const catalogProfileOrder: readonly SquadProfile['type'][] = [
  'china_optimized',
  'international_network',
  'broadband',
]

export function buildCatalogFilterOptions(
  profiles: readonly (SquadProfile | null | undefined)[],
  t: (key: string) => string,
): CatalogFilterOption[] {
  const present = catalogProfileOrder
    .map((type) => ({
      value: type as CatalogProfileFilter,
      label: t(profileTypeMeta(type).labelKey),
      count: profiles.filter((profile) => profile?.type === type).length,
      icon: profileTypeMeta(type).icon,
    }))
    .filter((option) => option.count > 0)
  return [
    { value: 'all', label: t('payg.filterAll'), count: profiles.length, icon: 'i-ph-squares-four' },
    ...present,
  ]
}
