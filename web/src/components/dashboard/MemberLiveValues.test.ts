import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick, shallowRef } from 'vue'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import MemberLiveValues from './MemberLiveValues.vue'

vi.mock('@/composables/useMotionPreferences', () => ({ useMotionPreferences: () => ({ reducedMotion: shallowRef(true) }) }))
vi.mock('@/i18n', () => ({
  useI18n: () => ({ t: (key: string, values?: Record<string, string | number>) => values ? `${values.value ?? key}/s` : key }),
}))

const metrics: XNodeUserMetrics = {
  activityStatus: 'online', activityExpiresAt: null, fetchedAt: '2026-11-22T00:00:00Z',
  connections: 3, totalConnections: '9007199254740993', activeIps: 5, activeLeases: 2, uploadBytesPerSecond: 1024,
  downloadBytesPerSecond: 2097152, incomplete: true, limited: false, reasons: [],
  exceededReasons: [], blockPendingSeconds: null,
}
const limited: XNodeUserMetrics = { ...metrics, connectionLimit: 5, establishedConnectionLimit: 10, activeIpLimit: 1 }

describe('member live values', () => {
  it('separates transfer rates from exact counts while no limits are configured', () => {
    const wrapper = mount(MemberLiveValues, { props: { metrics }, global: { stubs: { UIcon: true } } })
    expect(wrapper.get('[data-metric="download"]').text()).toContain('2MiB/s')
    expect(wrapper.get('[data-metric="upload"]').text()).toContain('1KiB/s')
    expect(wrapper.get('[data-metric="totalRate"]').text()).toContain('2MiB/s')
    expect(wrapper.get('[data-metric="activeConnections"] dd').text()).toContain('3')
    expect(wrapper.get('[data-metric="openConnections"] dd').text()).toContain('9007199254740993')
    expect(wrapper.get('[data-metric="activeIps"] dd').text()).toContain('2')
    expect(wrapper.find('.live-limits').exists()).toBe(false)
    expect(wrapper.find('[role="progressbar"]').exists()).toBe(false)
    expect(wrapper.find('[aria-live]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps missing totals unknown while retaining fresh zero rates', async () => {
    const wrapper = mount(MemberLiveValues, { props: { metrics: null }, global: { stubs: { UIcon: true } } })
    expect(wrapper.text()).toContain('common.notAvailable')
    await wrapper.setProps({ metrics: { ...metrics, totalConnections: undefined, downloadBytesPerSecond: 0 } })
    expect(wrapper.get('[data-metric="openConnections"] dd').text()).toContain('common.notAvailable')
    expect(wrapper.get('[data-metric="download"]').text()).toContain('0B/s')
    wrapper.unmount()
  })

  it('renders configured limits as labelled progress rows and highlights exceedance', () => {
    const wrapper = mount(MemberLiveValues, { props: { metrics: limited }, global: { stubs: { UIcon: true } } })
    const bars = wrapper.findAll('[role="progressbar"]')
    expect(bars).toHaveLength(3)
    expect(bars[0]?.attributes('aria-valuenow')).toBe('3')
    expect(bars[0]?.attributes('aria-valuemax')).toBe('5')
    expect(wrapper.get('[data-metric="activeIps"]').attributes('data-level')).toBe('critical')
    expect(wrapper.get('[data-metric="activeConnections"]').attributes('data-level')).toBe('warn')
    expect(wrapper.get('[data-metric="activeConnections"] .live-limit__percent').text()).toBe('60%')
    expect(wrapper.get('[data-metric="activeIps"]').classes()).toContain('live-limit--exceeded')
    expect(wrapper.get('[data-metric="activeConnections"]').classes()).not.toContain('live-limit--exceeded')
    wrapper.unmount()
  })

  it('renders counts with MemberMetricValue without separate trend badges', async () => {
    const wrapper = mount(MemberLiveValues, { props: { metrics: limited }, global: { stubs: { UIcon: true } } })
    expect(wrapper.get('[data-metric="activeIps"] .member-metric-value__number').text()).toBe('2')
    await wrapper.setProps({ metrics: { ...limited, connections: 4, activeIps: 9, activeLeases: 3 } })
    await nextTick()
    expect(wrapper.find('.live-limit__trend').exists()).toBe(false)
    expect(wrapper.get('[data-metric="activeConnections"] .member-metric-value__number').text()).toBe('4')
    expect(wrapper.get('[data-metric="activeIps"] .member-metric-value__number').text()).toBe('3')
    wrapper.unmount()
  })
})
