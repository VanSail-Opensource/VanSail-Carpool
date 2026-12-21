import type { AdvancedFeatureState } from '@/api/advanced'

export type FingerprintOS = 'off' | 'win11' | 'macos' | 'ios' | 'android'
export type FingerprintNetwork = 'normal' | 'cellular'
export type FingerprintProfileValue = AdvancedFeatureState['fingerprintProfile']

export interface FingerprintSpec {
  id: Exclude<FingerprintOS, 'off'>
  icon: string
  ttl: number
  winV4: number
  wscale: number
  ipidZero: boolean
  options: readonly string[]
  optionCodes: string
}

export const FINGERPRINT_OS_SPECS: readonly FingerprintSpec[] = [
  {
    id: 'win11',
    icon: 'i-ph-windows-logo',
    ttl: 128,
    winV4: 64240,
    wscale: 8,
    ipidZero: false,
    options: ['MSS', 'NOP', 'WS', 'NOP', 'NOP', 'SACKP'],
    optionCodes: '2-1-3-1-1-4',
  },
  {
    id: 'macos',
    icon: 'i-ph-apple-logo',
    ttl: 64,
    winV4: 65535,
    wscale: 6,
    ipidZero: true,
    options: ['MSS', 'NOP', 'WS', 'NOP', 'NOP', 'TS', 'SACKP', 'EOL', 'EOL'],
    optionCodes: '2-1-3-1-1-8-4-0-0',
  },
  {
    id: 'ios',
    icon: 'i-ph-device-mobile-camera',
    ttl: 64,
    winV4: 65535,
    wscale: 6,
    ipidZero: true,
    options: ['MSS', 'NOP', 'WS', 'NOP', 'NOP', 'TS', 'SACKP', 'EOL', 'EOL'],
    optionCodes: '2-1-3-1-1-8-4-0-0',
  },
  {
    id: 'android',
    icon: 'i-ph-android-logo',
    ttl: 64,
    winV4: 65535,
    wscale: 8,
    ipidZero: false,
    options: ['MSS', 'SACKP', 'TS', 'NOP', 'WS'],
    optionCodes: '2-4-8-1-3',
  },
] as const

export function splitFingerprintProfile(value: string | null | undefined): { os: FingerprintOS; network: FingerprintNetwork } {
  const raw = value || 'off'
  if (raw === 'off') return { os: 'off', network: 'normal' }
  const cellular = raw.endsWith('_cellular')
  const base = cellular ? raw.slice(0, -'_cellular'.length) : raw
  if (base === 'win11' || base === 'macos' || base === 'ios' || base === 'android') {
    return { os: base, network: cellular ? 'cellular' : 'normal' }
  }
  return { os: 'off', network: 'normal' }
}

export function composeFingerprintProfile(os: FingerprintOS, network: FingerprintNetwork): FingerprintProfileValue {
  if (os === 'off') return 'off'
  return (network === 'cellular' ? `${os}_cellular` : os) as FingerprintProfileValue
}

export function profileMSS(network: FingerprintNetwork): { v4: number; v6: number } {
  return network === 'cellular' ? { v4: 1360, v6: 1220 } : { v4: 1460, v6: 1440 }
}

export function profileJA4T(spec: FingerprintSpec, network: FingerprintNetwork): string {
  const { v4 } = profileMSS(network)
  return `${spec.winV4}_${spec.optionCodes}_${v4}_${spec.wscale}`
}
