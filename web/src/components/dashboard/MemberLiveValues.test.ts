import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { shallowRef } from 'vue'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import MemberLiveValues from './MemberLiveValues.vue'

vi.mock('@/composables/useMotionPreferences', () => ({ useMotionPreferences: () => ({ reducedMotion: shallowRef(true) }) }))
vi.mock('@/i18n', () => ({
  useI18n: () => ({ t: (key: string, values?: Record<string, string | number>) => values ? `${values.value ?? key}/s` : key }),
}))

const metrics: XNodeUserMetrics = {
  activityStatus: 'online',
  activityExpiresAt: null,
  fetchedAt: '2026-11-22T00:00:00Z',
  uploadBytesPerSecond: 1024,
  downloadBytesPerSecond: 2097152,
  maxAbuseScore: 0.18,
  maxAbuseTier: 0,
  maxAbuseNodeName: 'Tokyo',
  abuseScoreAvailable: true,
  incomplete: false,
  limited: false,
  reasons: [],
  exceededReasons: [],
  blockPendingSeconds: null,
}

describe('member live values', () => {
  it('renders throughput tiles and the risk score card', () => {
    const wrapper = mount(MemberLiveValues, {
      props: { metrics },
      global: { stubs: { UIcon: true, UBadge: true, UButton: true, RouterLink: true } },
    })
    expect(wrapper.get('[data-metric="download"]').text()).toContain('2MiB/s')
    expect(wrapper.get('[data-metric="upload"]').text()).toContain('1KiB/s')
    expect(wrapper.get('[data-metric="totalRate"]').text()).toContain('2MiB/s')
    expect(wrapper.find('.abuse-tile').exists()).toBe(true)
    expect(wrapper.text()).toContain('0.18')
    wrapper.unmount()
  })
})
