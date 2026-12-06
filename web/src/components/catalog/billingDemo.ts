import { between, ease } from '@/components/common/illustrationTimeline'

export type BillingDemoMode = 'traffic' | 'hourly'

export const billingDemoSteps = {
  traffic: [
    { id: 'fund', icon: 'i-ph-wallet-bold', points: ['i-ph-wallet-bold', 'i-ph-arrows-down-up-bold', 'i-ph-hard-drives-bold'] },
    { id: 'connect', icon: 'i-ph-plugs-connected-bold', points: ['i-ph-hard-drives-bold', 'i-ph-play-circle-bold', 'i-ph-wallet-bold'] },
    { id: 'firstBlock', icon: 'i-ph-cube-bold', points: ['i-ph-gauge-bold', 'i-ph-cube-bold', 'i-ph-stack-bold'] },
    { id: 'useCredit', icon: 'i-ph-arrows-down-up-bold', points: ['i-ph-stack-bold', 'i-ph-chart-pie-bold', 'i-ph-wallet-bold'] },
    { id: 'nextBlock', icon: 'i-ph-plus-circle-bold', points: ['i-ph-arrows-down-up-bold', 'i-ph-plus-circle-bold', 'i-ph-coins-bold'] },
    { id: 'reconnect', icon: 'i-ph-arrows-clockwise-bold', points: ['i-ph-hard-drives-bold', 'i-ph-stack-bold', 'i-ph-shield-check-bold'] },
    { id: 'perNode', icon: 'i-ph-hard-drives-bold', points: ['i-ph-gauge-bold', 'i-ph-hard-drives-bold', 'i-ph-tag-bold'] },
    { id: 'expire', icon: 'i-ph-hourglass-bold', points: ['i-ph-hourglass-bold', 'i-ph-pause-circle-bold', 'i-ph-wallet-bold'] },
    { id: 'review', icon: 'i-ph-chart-line-bold', points: ['i-ph-hard-drives-bold', 'i-ph-chart-bar-bold', 'i-ph-magnifying-glass-bold'] },
  ],
  hourly: [
    { id: 'reviewEnable', icon: 'i-ph-wallet-bold', points: ['i-ph-clock-bold', 'i-ph-coins-bold', 'i-ph-check-circle-bold'] },
    { id: 'enable', icon: 'i-ph-play-circle-bold', points: ['i-ph-play-circle-bold', 'i-ph-clock-bold', 'i-ph-coins-bold'] },
    { id: 'unlimited', icon: 'i-ph-gauge-bold', points: ['i-ph-arrows-down-up-bold', 'i-ph-infinity-bold', 'i-ph-wallet-bold'] },
    { id: 'renew', icon: 'i-ph-clock-clockwise-bold', points: ['i-ph-moon-bold', 'i-ph-hard-drives-bold', 'i-ph-coins-bold'] },
    { id: 'disable', icon: 'i-ph-stop-circle-bold', points: ['i-ph-stop-circle-bold', 'i-ph-coins-bold', 'i-ph-arrow-clockwise-bold'] },
    { id: 'suspend', icon: 'i-ph-warning-circle-bold', points: ['i-ph-wallet-bold', 'i-ph-shield-check-bold', 'i-ph-play-circle-bold'] },
  ],
} as const

// Illustrative snapshots only: traffic uses whole binary-GB blocks; pay by hour
// bills time per enabled squad without byte quotas. No values enter account
// state, quotes or APIs.
export const trafficDemoFrames = [
  { usageMiB: 0 }, { usageMiB: 0 }, { usageMiB: 100 },
  { usageMiB: 512 }, { usageMiB: 1536 }, { usageMiB: 1536 },
  { usageMiB: 1536 }, { usageMiB: 1536 }, { usageMiB: 1536 },
] as const

export const hourlyDemoFrames = [
  { time: '12:00', balance: '3.50', debit: '0.00' },
  { time: '12:00', balance: '1.50', debit: '2.00' },
  { time: '13:15', balance: '1.50', debit: '0.00' },
  { time: '14:00', balance: '0.50', debit: '1.00' },
  { time: '14:20', balance: '0.50', debit: '0.00' },
  { time: '15:00', balance: '0.50', debit: '0.00' },
] as const

/** Usage moves continuously; the wallet changes only at block boundaries. */
export function trafficDemoState(step: number, phase: number) {
  const current = trafficDemoFrames[step] ?? trafficDemoFrames[0]
  const previous = trafficDemoFrames[Math.max(0, step - 1)] ?? trafficDemoFrames[0]
  const usageMiB = Math.round(previous.usageMiB + (current.usageMiB - previous.usageMiB) * ease(between(phase, .12, .7)))
  const blocks = usageMiB < 100 ? 0 : Math.max(1, Math.ceil(usageMiB / 1024))
  const expired = step > 7 || (step === 7 && phase >= .62)
  const funded = step > 0 || phase >= .45
  return {
    usageMiB, blocks, expired, funded,
    creditMiB: expired ? 0 : Math.max(0, blocks * 1024 - usageMiB),
    balance: (funded ? 10 - blocks : 0).toFixed(2),
    connected: step === 0 ? false : step === 1 ? phase >= .3 : step === 5 ? phase >= .4 : true,
  }
}

/** Reviewed minimum, upfront payment and hourly renewal stay distinct with no traffic quota. */
export function hourlyDemoState(step: number, phase: number) {
  const current = hourlyDemoFrames[step] ?? hourlyDemoFrames[0]
  const previous = hourlyDemoFrames[Math.max(0, step - 1)] ?? hourlyDemoFrames[0]
  const actionAt = step === 3 ? .62 : .32
  const acted = phase >= actionAt
  const charging = step === 1 || step === 3
  const balance = charging && !acted ? previous.balance : current.balance
  const enabled = step === 0 ? false : step === 1 ? acted : step < 4 || (step === 4 && !acted)
  const suspended = step === 5 && acted
  const trafficProgress = step < 2 ? 0 : step === 2 ? Math.round(100 * ease(between(phase, .08, .85))) : 100
  return {
    balance, enabled, suspended, trafficProgress,
    debit: charging && acted ? current.debit : '0.00',
    time: step === 3 && !acted ? '13:59' : step === 5 && !acted ? '14:59' : current.time,
  }
}
