import { describe, expect, it } from 'vitest'

import { createMemberRouter } from './index'

const router = createMemberRouter()

describe('member routes', () => {
  it('has the primary phone tabs ready before their first tap', () => {
    for (const path of ['/home', '/catalog', '/activity', '/settings']) {
      const route = router.resolve(path).matched[0]
      expect(typeof route?.components?.default).toBe('object')
    }
    expect(typeof router.resolve('/subscription').matched[0]?.components?.default).toBe('function')
  })

  it('registers the Community route without adding primary navigation state', () => {
    const route = router.getRoutes().find((entry) => entry.name === 'community')

    expect(route?.path).toBe('/community')
  })
})
