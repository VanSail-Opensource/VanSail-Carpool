import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api } from '@/api/client'
import AdminUserBalanceAdjustment from './AdminUserBalanceAdjustment.vue'

afterEach(() => vi.restoreAllMocks())

describe('administrator balance adjustment recovery', () => {
  it('locks the reviewed amount while an adjustment is pending', async () => {
    let finish!: (value: Awaited<ReturnType<typeof api.adjustBalance>>) => void
    const adjust = vi.spyOn(api, 'adjustBalance').mockReturnValue(new Promise(resolve => { finish = resolve }))
    const wrapper = mount(AdminUserBalanceAdjustment, {
      props: { userId: 'member-1', memberName: 'Marina', balance: '25.00 TXB' },
      global: { stubs: {
        Slideover: { props: ['open', 'title'], template: '<section v-if="open"><h2>{{ title }}</h2><slot name="body" /></section>' },
        FormField: { template: '<div><slot /></div>' }, InlineNotice: true,
      } },
    })
    await wrapper.get('button').trigger('click')
    expect(wrapper.get('h2').text()).toContain('Marina')
    expect(wrapper.get('.adjustment-context').text()).toContain('member-1')
    expect(wrapper.get('.adjustment-context').text()).toContain('25.00 TXB')
    await wrapper.get('#profile-balance-adjustment').setValue('12.50')
    await wrapper.get('input[maxlength="300"]').setValue('Reviewed adjustment')
    await wrapper.findAll('.row-actions button')[0]!.trigger('click')
    await flushPromises()
    expect(wrapper.get('#profile-balance-adjustment').attributes('disabled')).toBeDefined()
    await wrapper.findAll('.row-actions button')[0]!.trigger('click')
    expect(adjust).toHaveBeenCalledExactlyOnceWith('member-1', '1250', 'Reviewed adjustment', expect.any(String))
    finish({} as Awaited<ReturnType<typeof api.adjustBalance>>)
    await flushPromises()
    wrapper.unmount()
  })

  it('reuses an ambiguous attempt only for the same member, delta and reason', async () => {
    const adjust = vi.spyOn(api, 'adjustBalance').mockRejectedValue(new Error('connection closed after commit'))
    const wrapper = mount(AdminUserBalanceAdjustment, {
      props: { userId: 'member-1' },
      global: { stubs: {
        Slideover: { props: ['open'], template: '<section v-if="open"><slot name="body" /></section>' },
        FormField: { template: '<div><slot /></div>' },
        InlineNotice: true,
      } },
    })
    const open = async () => { await wrapper.get('button').trigger('click'); await flushPromises() }
    expect(wrapper.find('#profile-balance-adjustment').exists()).toBe(false)
    await open()
    const amountInput = () => wrapper.get('#profile-balance-adjustment')
    const reasonInput = () => wrapper.get('input[maxlength="300"]')
    await amountInput().setValue('12.50')
    await reasonInput().setValue('Manual correction')
    const submit = async (index: number) => {
      await wrapper.findAll('.row-actions button')[index].trigger('click')
      await flushPromises()
    }
    await submit(0)
    await submit(0)
    await submit(1)
    expect(adjust.mock.calls[0]).toEqual(['member-1', '1250', 'Manual correction', expect.any(String)])
    expect(adjust.mock.calls[1][3]).toBe(adjust.mock.calls[0][3])
    expect(adjust.mock.calls[2][3]).not.toBe(adjust.mock.calls[0][3])
    await reasonInput().setValue('Second correction')
    await submit(0)
    expect(adjust.mock.calls[3][3]).not.toBe(adjust.mock.calls[0][3])
    await reasonInput().setValue('Manual correction')
    adjust.mockResolvedValue({} as Awaited<ReturnType<typeof api.adjustBalance>>)
    await submit(0)
    expect(adjust.mock.calls[4][3]).toBe(adjust.mock.calls[0][3])
    expect(wrapper.find('#profile-balance-adjustment').exists()).toBe(false)
    await open()
    await amountInput().setValue('12.50')
    await reasonInput().setValue('Manual correction')
    await submit(0)
    expect(adjust.mock.calls[5][3]).not.toBe(adjust.mock.calls[0][3])
    wrapper.unmount()
  })
})
