import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { preferencesApi } from '@/api/preferences'
import { usePreferencesStore } from '@/stores/preferences'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import ComingSoonLinks from './ComingSoonLinks.vue'

afterEach(() => vi.restoreAllMocks())

describe('ComingSoonLinks navigation', () => {
  it('keeps member-tool actions inside Vue Router history', async () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { template: '<div />' } }],
    })
    await router.push('/home')
    await router.isReady()
    const pinia = createPinia()
    vi.spyOn(preferencesApi, 'get').mockResolvedValue({ paygEnabled: true, paygSquads: {}, activeCombo: true, showAroundTx: true, showActivity: false, includeNodePrices: true, showReferralUsername: true, notifications: { combos: true, traffic: true, money: true, activity: true, account: true } })
    usePreferencesStore(pinia).bind('around-member')
    await flushPromises()
    const wrapper = mount(ComingSoonLinks, { props: { hasValidCombo: true }, global: { plugins: [pinia, router] } })
    const launchURL = window.location.href
    const actions = wrapper.findAll('.home-around__link')
    const destinations = ['/advanced', '/ai-assisted-control', '/affiliates', '/community']

    expect(actions).toHaveLength(destinations.length)
    for (const [index, destination] of destinations.entries()) {
      expect(actions[index].attributes('href')).toBeUndefined()
      await actions[index].trigger('click')
      await new Promise<void>((resolve) => setTimeout(resolve, 0))
      expect(router.currentRoute.value.path).toBe(destination)
      expect(window.location.href).toBe(launchURL)
      await router.push('/home')
    }
    const chips = wrapper.findAll('.home-around__chips button')
    const chipDestinations = ['/advanced/diy', '/advanced/fingerprint', '/advanced/eim-nat', '/advanced/abuse-score']
    expect(chips).toHaveLength(chipDestinations.length)
    for (const [index, destination] of chipDestinations.entries()) {
      expect(chips[index].attributes('href')).toBeUndefined()
      await chips[index].trigger('click')
      await new Promise<void>((resolve) => setTimeout(resolve, 0))
      expect(router.currentRoute.value.path).toBe(destination)
      expect(window.location.href).toBe(launchURL)
      await router.push('/home')
    }
    wrapper.unmount()
  })

  it('keeps AI assisted control available without granting paid community tools', () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { template: '<div />' } }],
    })
    const wrapper = mount(ComingSoonLinks, { props: { hasValidCombo: false }, global: { plugins: [createPinia(), router] } })

    expect(wrapper.find('.home-around').exists()).toBe(true)
    expect(wrapper.findAll('.home-around__link')).toHaveLength(2)
    expect(wrapper.text()).toContain('Advanced Features')
    expect(wrapper.text()).toContain('AI assisted control')
    wrapper.unmount()
  })
})
