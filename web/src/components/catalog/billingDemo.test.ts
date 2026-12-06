import { describe, expect, it } from 'vitest'
import { hourlyDemoState, trafficDemoState } from './billingDemo'

describe('synthetic billing film boundaries', () => {
  it('keeps wallet debits discrete while traffic counters move', () => {
    expect(trafficDemoState(2, .4).blocks).toBe(0)
    expect(trafficDemoState(2, .7)).toMatchObject({ blocks: 1, usageMiB: 100, creditMiB: 924, balance: '9.00' })
    for (const phase of [0, .2, .5, .8, 1]) expect(trafficDemoState(3, phase).balance).toBe('9.00')
    expect(trafficDemoState(4, .4).blocks).toBe(1)
    expect(trafficDemoState(4, 1)).toMatchObject({ blocks: 2, usageMiB: 1536, creditMiB: 512, balance: '8.00' })
  })

  it('does not invent charges on connection, reconnection or idle expiry', () => {
    expect(trafficDemoState(0, 0)).toMatchObject({ funded: false, balance: '0.00', connected: false })
    expect(trafficDemoState(0, 1)).toMatchObject({ funded: true, balance: '10.00', blocks: 0 })
    expect(trafficDemoState(1, 1).balance).toBe('10.00')
    expect(trafficDemoState(5, 0)).toMatchObject({ connected: false, creditMiB: 512, balance: '8.00' })
    expect(trafficDemoState(5, 1)).toMatchObject({ connected: true, creditMiB: 512, balance: '8.00' })
    expect(trafficDemoState(7, 1)).toMatchObject({ expired: true, creditMiB: 0, balance: '8.00' })
    expect(trafficDemoState(8, 0)).toMatchObject({ expired: true, creditMiB: 0, balance: '8.00' })
  })

  it('separates minimum prepayment, unlimited traffic, hourly renewal, early disable and unfunded stop', () => {
    for (const phase of [0, .4, 1]) expect(hourlyDemoState(0, phase)).toMatchObject({ enabled: false, balance: '3.50', debit: '0.00' })
    expect(hourlyDemoState(1, 0)).toMatchObject({ enabled: false, balance: '3.50' })
    expect(hourlyDemoState(1, 1)).toMatchObject({ enabled: true, balance: '1.50', debit: '2.00' })
    expect(hourlyDemoState(2, 1)).toMatchObject({ enabled: true, balance: '1.50', debit: '0.00', trafficProgress: 100 })
    expect(hourlyDemoState(3, 0)).toMatchObject({ enabled: true, balance: '1.50', debit: '0.00' })
    expect(hourlyDemoState(3, 1)).toMatchObject({ enabled: true, balance: '0.50', debit: '1.00' })
    expect(hourlyDemoState(4, 1)).toMatchObject({ enabled: false, balance: '0.50', debit: '0.00' })
    expect(hourlyDemoState(5, 1)).toMatchObject({ enabled: false, suspended: true, balance: '0.50', debit: '0.00' })
  })
})
