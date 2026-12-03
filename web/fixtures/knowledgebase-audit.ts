import type { AssistantToken } from '@/api/aiAssistedControl'

// All account and credential data in this development fixture is synthetic.
const url = new URL(location.href)
url.searchParams.set('shell', '')
if (!url.searchParams.has('mode')) url.searchParams.set('mode', 'knowledge')
if (url.searchParams.has('new-user')) url.searchParams.set('zero-balance', '')
history.replaceState(null, '', url)
const params = url.searchParams
const root = '/api/v1/me/ai-assisted-control'
const tokens: AssistantToken[] = []
let activeCode: { name: string; expiresAt: number } | undefined
let nextID = 0
let unblockReads: (() => void) | undefined
const waitForReads = params.has('hold') ? new Promise<void>(resolve => { unblockReads = resolve }) : undefined
const nowAt = (offset: number) => new Date(Date.now() + offset).toISOString()

function addToken(name: string) {
  const item = { id: 'fixture-token-' + ++nextID, name, createdAt: nowAt(0), expiresAt: nowAt(86_400_000) }
  tokens.unshift(item)
  return item
}
if (params.has('populated')) {
  const item = addToken('Documentation assistant')
  tokens[0] = { ...item, renewedAt: nowAt(-60_000), createdAt: nowAt(-3_600_000) }
}

const state = {
  codes: 0, reads: 0, revocations: 0, unexpected: [] as string[],
  failList: params.has('fail-list'), failCode: params.has('fail-code'), failRevoke: false,
  releaseReads() { unblockReads?.() },
  exchange() {
    if (!activeCode || activeCode.expiresAt <= Date.now()) return false
    addToken(activeCode.name)
    activeCode = undefined
    return true
  },
}
Object.assign(window, { __knowledgebaseAudit: state })
const nativeFetch = window.fetch.bind(window)
const json = (value: unknown, status = 200) => new Response(JSON.stringify(value), {
  status, headers: { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' },
})
const failed = () => json({ code: 'FIXTURE_FAILURE', message: 'Fixture failure' }, 503)

window.fetch = async (input, init) => {
  const request = new Request(input, init)
  const target = new URL(request.url)
  const path = target.pathname
  if (target.origin === location.origin && path.startsWith(root + '/') && request.cache === 'no-store') {
    if (path === root + '/tokens' && request.method === 'GET') {
      state.reads++
      await waitForReads
      return state.failList ? failed() : json({ items: tokens })
    }
    if (path === root + '/otp' && request.method === 'POST') {
      if (state.failCode) return failed()
      const { name } = await request.json()
      activeCode = { name: name || 'AI assistant', expiresAt: Date.now() + (params.has('short-code') ? 2_000 : 300_000) }
      return json({ otp: 'synthetic-onetime-' + ++state.codes, expiresAt: new Date(activeCode.expiresAt).toISOString() }, 201)
    }
    if (path.startsWith(root + '/tokens/') && request.method === 'DELETE') {
      if (state.failRevoke) return failed()
      const index = tokens.findIndex(item => item.id === decodeURIComponent(path.slice((root + '/tokens/').length)))
      if (index >= 0) tokens.splice(index, 1)
      state.revocations++
      return new Response(null, { status: 204 })
    }
  }
  if (target.origin !== location.origin || path.startsWith('/api/')) {
    state.unexpected.push(request.method + ' ' + path)
    throw new Error('Unexpected fixture request')
  }
  return nativeFetch(input, init)
}
await import('./subscription-audit')
