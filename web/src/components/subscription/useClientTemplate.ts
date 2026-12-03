import { computed, shallowRef, type DeepReadonly } from 'vue'
import type { XNodeSubscription } from '@/api/xnodeMember'

export const subscriptionFormats = ['base64', 'native', 'xray', 'sing-box', 'clash', 'stash'] as const
export type SubscriptionFormat = typeof subscriptionFormats[number]
export const accountTemplate = '@default'
const key = (format: SubscriptionFormat) => `carpool.template.${format}`

export function useClientTemplate(metadata: () => DeepReadonly<XNodeSubscription> | null, format: () => SubscriptionFormat) {
  const remembered = shallowRef<Partial<Record<SubscriptionFormat, string>>>({})
  try {
    for (const client of subscriptionFormats) {
      const id = globalThis.localStorage?.getItem(key(client))
      if (id) remembered.value[client] = id
    }
  } catch { /* Preferences remain available in memory when storage is blocked. */ }

  const options = computed(() => metadata()?.templateOptions?.[format()] ?? [])
  const template = computed({
    get() {
      const id = remembered.value[format()]
      return id && options.value.some(item => item.id === id) ? id : accountTemplate
    },
    set(id: string) {
      if (id !== accountTemplate && !options.value.some(item => item.id === id)) return
      const client = format()
      remembered.value = { ...remembered.value, [client]: id }
      try {
        if (id === accountTemplate) globalThis.localStorage?.removeItem(key(client))
        else globalThis.localStorage?.setItem(key(client), id)
      } catch { /* Selection still applies to the current link. */ }
    },
  })
  return { options, template }
}

export function clientDownloadURL(base: string, format: SubscriptionFormat, template: string): string {
  const url = new URL(base, location.origin)
  url.searchParams.set('format', format)
  if (template === accountTemplate) url.searchParams.delete('template')
  else url.searchParams.set('template', template)
  return url.href
}
