import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import BrowserLanding from './BrowserLanding.vue'

const session = reactive({ isAdmin: false, state: { kind: 'anonymous' }, config: { miniAppUrl: '' }, error: null })
vi.mock('./session', () => ({ useBrowserSession: () => session }))

describe('an administrator signing in from another tab', () => {
  it.each([
    ['/admin/users/member?tab=history#billing', '/admin/users/member?tab=history#billing'],
    ['/admin/access#token=unused', '/admin/overview'],
    ['//other.example/admin/users', '/admin/overview'],
  ])('resumes a refreshed session from the entrance with returnTo=%s', async (returnTo, expected) => {
    const placeholder = { render: () => null }
    const router = createRouter({ history: createMemoryHistory(), routes: [
      { path: '/', name: 'browser-entry', component: placeholder },
      { path: '/admin/users/:id', component: placeholder, meta: { console: true } },
      { path: '/admin/access', component: placeholder, meta: { public: true } },
      { path: '/admin/overview', component: placeholder, meta: { console: true } },
    ] })
    session.isAdmin = false
    await router.push({ path: '/', query: { returnTo } })
    const wrapper = mount(BrowserLanding, { global: { plugins: [router], stubs: { BrowserPreferences: true, UIcon: true, UButton: true } } })
    expect(router.currentRoute.value.name).toBe('browser-entry')
    session.isAdmin = true
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe(expected)
    wrapper.unmount()
  })
})
