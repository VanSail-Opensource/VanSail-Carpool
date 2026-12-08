import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { h, shallowRef, type ShallowRef } from 'vue'
import { hourlyFixture } from '../../../fixtures/hourly-data'
import { t } from '@/i18n'
import HourlyPage from './HourlyPage.vue'
import HourlySquadCard from './HourlySquadCard.vue'
import type { useHourly } from './useHourly'
import type { OperationReceipt } from '@/api/types'
import type { HourlyView } from '@/api/hourly'

let state: ReturnType<typeof useHourly>
let snapshot: ShallowRef<HourlyView | null>
vi.mock('./useHourly', () => ({ useHourly: () => state }))
const Button = { props: ['label', 'disabled'], emits: ['click'], render(this: { label: string; disabled: boolean; $emit: (event: string) => void }) { return h('button', { disabled: this.disabled, onClick: () => this.$emit('click') }, this.label) } }
const Confirm = { props: ['open', 'description', 'confirmLabel'], emits: ['confirm'], render(this: { open: boolean; description: string; confirmLabel: string; $emit: (event: string) => void }) { return this.open ? h('section', { 'data-confirm': '' }, [h('p', this.description), h('button', { onClick: () => this.$emit('confirm') }, this.confirmLabel)]) : null } }
const Code = { props: ['open'], emits: ['submit'], render(this: { open: boolean; $emit: (event: string, value: string) => void }) { return this.open ? h('button', { 'data-code': '', onClick: () => this.$emit('submit', 'secret-code') }) : null } }
function setup(query = '') {
  const view = hourlyFixture(new URLSearchParams(query)).view
  snapshot = shallowRef(view)
  state = {
    value: snapshot, loading: shallowRef(false), liveReady: shallowRef(true), refreshing: shallowRef(false), error: shallowRef(null), hasData: shallowRef(true),
    busy: shallowRef(false), submitting: shallowRef(false), actionError: shallowRef(null), refresh: vi.fn(),
    activate: vi.fn().mockResolvedValue(true), disable: vi.fn().mockResolvedValue(true),
    operation: { receipt: shallowRef(query.includes('failed') ? { id: 'failed', kind: 'hourly_access', status: 'failed', errorCode: 'HOURLY_LEGACY_ACTIVE', createdAt: '', updatedAt: '', completedAt: null } satisfies OperationReceipt : null), polling: shallowRef(false), checking: shallowRef(false), error: shallowRef(null), terminal: shallowRef(false), track: vi.fn(), refresh: vi.fn(), reset: vi.fn() },
  } as unknown as ReturnType<typeof useHourly>
  return mount(HourlyPage, { global: { stubs: { UButton: Button, ConfirmDialog: Confirm, HourlyDisableDialog: Confirm, SquadActivationDialog: Code, StatusBadge: { props: ['label'], template: '<span data-status>{{ label }}</span>' }, SquadPricingCard: { template: '<article><slot name="status" /><slot name="price" /><slot /></article>' }, SquadProfileSummary: true, InlineNotice: { props: ['title'], template: '<div><strong v-if="title">{{ title }}</strong><slot /></div>' }, OperationStatusNotice: { props: ['message'], template: '<p data-operation>{{ message }}</p>' } } } })
}
beforeEach(() => vi.clearAllMocks())

describe('hourly consent and access controls', () => {
  it('shows enrollment status and hourly renewal terms without repeating account totals', () => {
    const wrapper = setup('active')
    expect(wrapper.text()).toContain(t('hourly.status.active'))
    expect(wrapper.text()).toContain(t('hourly.renewsWhileIdle', { rate: '0.05 TXB' }))
    expect(wrapper.text()).toContain(t('hourly.billingNote'))
    wrapper.unmount()
  })
  it('presents explicit enable and disable actions instead of a switch', () => {
    const wrapper = setup('active')
    const labels = wrapper.findAll('button').map(button => button.text())
    expect(labels).toContain(t('hourly.enableAccess'))
    expect(labels).toContain(t('hourly.disableAccess'))
    wrapper.unmount()
  })
  it('acknowledges a confirmed activation with a purchase moment', async () => {
    const wrapper = setup('first')
    wrapper.findComponent(HourlySquadCard).vm.$emit('activate')
    await flushPromises()
    await wrapper.get('[data-confirm] button').trigger('click')
    await flushPromises()
    expect(state.activate).toHaveBeenCalled()

    const receipt = state.operation.receipt as unknown as ShallowRef<OperationReceipt | null>
    receipt.value = { id: 'activated', kind: 'xnode_hourly_activate', status: 'succeeded', createdAt: '', updatedAt: '', completedAt: null }
    await flushPromises()
    const moment = document.body.querySelector('[data-hourly-moment]')
    expect(moment).not.toBeNull()
    expect(moment?.getAttribute('data-tone')).toBe('acquired')
    expect(moment?.textContent).toContain(t('hourly.acquiredTitle'))
    expect(moment?.textContent).toContain(t('hourly.acquiredBody', { hours: 168, price: '8.40' }))
    wrapper.unmount()
  })
  it('dims a squad while confirming disable and shows a quiet release moment', async () => {
    const wrapper = setup('active')
    wrapper.findComponent(HourlySquadCard).vm.$emit('disable')
    await flushPromises()
    expect(wrapper.find('.hourly-squad--leaving').exists()).toBe(true)
    await wrapper.get('[data-confirm] button').trigger('click')
    await flushPromises()
    expect(state.disable).toHaveBeenCalled()

    const receipt = state.operation.receipt as unknown as ShallowRef<OperationReceipt | null>
    receipt.value = { id: 'released', kind: 'xnode_hourly_disable', status: 'succeeded', createdAt: '', updatedAt: '', completedAt: null }
    await flushPromises()
    const moment = document.body.querySelector('[data-hourly-moment]')
    expect(moment).not.toBeNull()
    expect(moment?.getAttribute('data-tone')).toBe('released')
    expect(moment?.textContent).toContain(t('hourly.releasedTitle'))
    expect(moment?.textContent).toContain(t('hourly.releasedNote'))
    expect(wrapper.find('.hourly-squad--released').exists()).toBe(true)
    wrapper.unmount()
  })
  it('shows the funding suspension notice only when an enrollment stopped for insufficient funds', async () => {
    const activeWrapper = setup('active')
    expect(activeWrapper.text()).not.toContain(t('hourly.fundingSuspendedTitle'))
    activeWrapper.unmount()

    const suspendedWrapper = setup('suspended')
    expect(suspendedWrapper.text()).toContain(t('hourly.fundingSuspendedTitle'))
    expect(suspendedWrapper.text()).toContain(t('hourly.fundingSuspendedBody'))
    suspendedWrapper.unmount()
  })
  it('retires an activation code dialog when its offer revision changes', async () => {
    const wrapper = setup('activation')
    wrapper.findComponent(HourlySquadCard).vm.$emit('activate')
    await flushPromises()
    const terms = wrapper.get('[data-confirm]').text()
    expect(terms).toContain('8.40 TXB')
    expect(terms).toContain('168 hours')
    expect(terms).toContain('not refunded')
    await wrapper.get('[data-confirm] button').trigger('click')
    expect(wrapper.find('[data-code]').exists()).toBe(true)
    const current = state.value.value!
    snapshot.value = { ...current, squads: current.squads.map((item, index) => index === 0 ? { ...item, offer: { ...item.offer, revision: '2' } } : item) }
    await flushPromises()
    expect(wrapper.find('[data-code]').exists()).toBe(false)
    expect(state.activate).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('retires disable consent when the paid enrollment is replaced', async () => {
    const wrapper = setup('active')
    wrapper.findComponent(HourlySquadCard).vm.$emit('disable')
    await flushPromises()
    const current = state.value.value!
    snapshot.value = { ...current, squads: current.squads.map((item, index) => index === 0 ? { ...item, enrollment: { ...item.enrollment!, id: 'replacement-enrollment' } } : item) }
    await flushPromises()
    expect(wrapper.find('[data-confirm]').exists()).toBe(false)
    expect(state.disable).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('shows a terminal refusal instead of promising an application that cannot complete', () => {
    const wrapper = setup('failed')
    expect(wrapper.get('[data-operation]').text()).toBe(t('hourly.result.HOURLY_LEGACY_ACTIVE'))
    expect(wrapper.get('[data-operation]').text()).not.toContain(t('hourly.applicationPending'))
    wrapper.unmount()
  })

  it('explains no refund and fresh prepayment before voluntary disable', async () => {
    const wrapper = setup('active')
    wrapper.findComponent(HourlySquadCard).vm.$emit('disable')
    await flushPromises()
    expect(state.disable).not.toHaveBeenCalled()
    expect(wrapper.get('[data-confirm]').text()).toContain('re-enable right away')
    expect(wrapper.get('[data-confirm]').text()).toContain('confirming the current terms and prepaying')
    expect(wrapper.get('[data-confirm]').text()).toContain('not refunded')
    await wrapper.get('[data-confirm] button').trigger('click')
    expect(state.disable).toHaveBeenCalledWith(state.value.value!.squads[0])
    wrapper.unmount()
  })
  it('blocks legacy accounts while leaving the grandfathered renewal explanation visible', () => {
    const wrapper = setup('legacy')
    expect(wrapper.text()).toContain(t('hourly.legacyBlocked'))
    expect(wrapper.findComponent(HourlySquadCard).exists()).toBe(false)
    expect(state.activate).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('collects required activation codes without submitting an unprotected activation', async () => {
    const wrapper = setup('activation')
    wrapper.findComponent(HourlySquadCard).vm.$emit('activate')
    await flushPromises()
    expect(state.activate).not.toHaveBeenCalled()
    expect(wrapper.find('[data-code]').exists()).toBe(false)
    await wrapper.get('[data-confirm] button').trigger('click')
    await wrapper.get('[data-code]').trigger('click')
    expect(state.activate).toHaveBeenCalledWith(state.value.value!.squads[0], 'secret-code')
    wrapper.unmount()
  })
})
