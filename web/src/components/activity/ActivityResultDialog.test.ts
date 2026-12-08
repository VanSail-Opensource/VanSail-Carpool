import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { ActivityResult } from '@/api/features'

import ActivityResultDialog from './ActivityResultDialog.vue'

afterEach(() => { vi.useRealTimers() })

const ModalStub = defineComponent({
  props: { open: Boolean },
  emits: ['update:open'],
  template: '<div data-modal><slot name="body" /><slot name="footer" /></div>',
})

function result(kind: ActivityResult['kind'], outcome: ActivityResult['outcome'], reward: ActivityResult['reward'] = { kind: 'none' }, extra: Partial<ActivityResult> = {}): ActivityResult {
  return {
    id: `${kind}-${outcome}`,
    kind,
    outcome,
    message: '',
    reward,
    balanceAfter: { currency: 'TXB', minor: '100', display: '1.00 TXB' },
    createdAt: '2026-08-11T00:00:00Z',
    ...extra,
  }
}

function mountDialog(activityResult: ActivityResult | null, checkingIn = false) {
  return mount(ActivityResultDialog, {
    props: { result: activityResult, checkingIn },
    global: {
      stubs: { Icon: true, Button: true, Modal: ModalStub },
    },
  })
}

describe('ActivityResultDialog', () => {
  it('shows fireworks only for a winning bet', () => {
    expect(mountDialog(result('bet', 'win')).find('.bet-fireworks').exists()).toBe(true)
    expect(mountDialog(result('bet', 'loss')).find('.bet-fireworks').exists()).toBe(false)
    expect(mountDialog(result('check_in', 'complete')).find('.bet-fireworks').exists()).toBe(false)
    expect(mountDialog(result('draw', 'complete')).find('.bet-fireworks').exists()).toBe(false)
  })

  it('shows the TXB amount added by a daily check-in', () => {
    expect(mountDialog(result('check_in', 'complete', { kind: 'txb_delta', txbDeltaMinor: '250' })).text()).toContain('Added today: 2.50 TXB')
  })

  it('runs the extra multiplying stage before revealing a boosted check-in', async () => {
    vi.useFakeTimers()
    const wrapper = mountDialog(null, true)
    await wrapper.setProps({
      checkingIn: false,
      result: result('check_in', 'complete', { kind: 'txb_delta', txbDeltaMinor: '300' }, { baseRewardTxbMinor: '200', boostCount: 3 }),
    })
    await vi.advanceTimersByTimeAsync(1300)
    expect(wrapper.find('.multiplier-stage').exists()).toBe(true)
    expect(wrapper.text()).toContain('1.5×')
    await vi.advanceTimersByTimeAsync(1300)
    expect(wrapper.find('.multiplier-stage').exists()).toBe(false)
    expect(wrapper.text()).toContain('Added today: 3.00 TXB')
    expect(wrapper.text()).toContain('2.00 TXB')
  })
})
