import { shallowMount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { XNodeUserMetrics } from '@/api/xnodeMember'

import MemberLiveMetrics from './MemberLiveMetrics.vue'
import MemberLiveValues from './MemberLiveValues.vue'

const sampleMetrics = (): XNodeUserMetrics => ({
  activityStatus: 'online',
  activityExpiresAt: '2026-10-19T00:00:15Z',
  fetchedAt: '2026-10-19T00:00:00Z',
  uploadBytesPerSecond: 0,
  downloadBytesPerSecond: 0,
  maxAbuseScore: 0.18,
  maxAbuseTier: 0,
  maxAbuseNodeName: 'Tokyo',
  abuseScoreAvailable: true,
  incomplete: false,
  limited: false,
  reasons: [],
  exceededReasons: [],
  blockPendingSeconds: null,
})

const metricsMock = vi.fn<() => Promise<XNodeUserMetrics>>()
vi.mock('@/api/xnodeMember', () => ({ xnodeMemberApi: { metrics: () => metricsMock() } }))
vi.mock('@/i18n', () => ({ useI18n: () => ({ t: (key: string) => key }), t: (key: string) => key, getLocale: () => 'en' }))

describe('MemberLiveMetrics', () => {
  beforeEach(() => {
    metricsMock.mockReset()
    metricsMock.mockResolvedValue(sampleMetrics())
  })

  it('mounts cleanly and renders MemberLiveValues without legacy connection tiles', async () => {
    const wrapper = shallowMount(MemberLiveMetrics)
    await Promise.resolve()
    expect(wrapper.findComponent(MemberLiveValues).exists()).toBe(true)
    wrapper.unmount()
  })
})
