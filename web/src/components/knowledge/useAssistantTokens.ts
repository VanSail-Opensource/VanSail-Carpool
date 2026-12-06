import { onMounted, onScopeDispose, shallowRef } from 'vue'
import { aiAssistedControlApi, type AssistantToken } from '@/api/aiAssistedControl'
import { localizedError } from '@/i18n'

export function useAssistantTokens() {
  const items = shallowRef<AssistantToken[] | null>(null)
  const loading = shallowRef(true)
  const revoking = shallowRef<string | null>(null)
  const revokedName = shallowRef('')
  const error = shallowRef('')
  let reading: AbortController | undefined
  let writing: AbortController | undefined
  let deadline: number | undefined

  function setItems(next: AssistantToken[]) {
    window.clearTimeout(deadline)
    const now = Date.now()
    items.value = next.filter(item => Date.parse(item.expiresAt) > now)
    if (!items.value.length) return
    const firstExpiry = Math.min(...items.value.map(item => Date.parse(item.expiresAt)))
    deadline = window.setTimeout(() => {
      setItems(items.value ?? [])
      if (!document.hidden) void load()
    }, firstExpiry - now)
  }

  async function load() {
    if (reading || writing) return
    const current = new AbortController()
    reading = current
    loading.value = true
    error.value = ''
    try {
      const result = await aiAssistedControlApi.listTokens(current.signal)
      if (!current.signal.aborted) setItems(result.items)
    } catch (caught) {
      if (!current.signal.aborted) error.value = localizedError(caught, 'knowledge.loadFailed')
    } finally {
      if (reading === current) {
        reading = undefined
        loading.value = false
      }
    }
  }

  async function revoke(item: AssistantToken) {
    if (writing) return
    reading?.abort()
    reading = undefined
    loading.value = false
    const current = new AbortController()
    writing = current
    revoking.value = item.id
    revokedName.value = ''
    error.value = ''
    try {
      await aiAssistedControlApi.revokeToken(item.id, current.signal)
      if (!current.signal.aborted) {
        setItems((items.value ?? []).filter(token => token.id !== item.id))
        revokedName.value = item.name
      }
    } catch (caught) {
      if (!current.signal.aborted) error.value = localizedError(caught, 'knowledge.revokeFailed')
    } finally {
      if (writing === current) {
        writing = undefined
        revoking.value = null
      }
    }
  }

  function onReturn() {
    if (document.hidden) return
    if (items.value) setItems(items.value)
    void load()
  }

  onMounted(() => {
    void load()
    window.addEventListener('focus', onReturn)
    window.addEventListener('pageshow', onReturn)
    document.addEventListener('visibilitychange', onReturn)
  })
  onScopeDispose(() => {
    window.clearTimeout(deadline)
    reading?.abort()
    writing?.abort()
    window.removeEventListener('focus', onReturn)
    window.removeEventListener('pageshow', onReturn)
    document.removeEventListener('visibilitychange', onReturn)
  })
  return { items, loading, revoking, revokedName, error, load, revoke }
}
