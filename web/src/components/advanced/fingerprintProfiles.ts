import type { AdvancedFeatureState } from '@/api/advanced'

export type FingerprintOS = 'off' | 'win11' | 'apple' | 'linux' | 'adaptive'
export type StaticFingerprintOS = 'win11' | 'apple' | 'linux'
export type FingerprintNetwork = 'passthrough' | 'normal' | 'cellular'
export type FingerprintProfileValue = AdvancedFeatureState['fingerprintProfile']

export interface FingerprintSpec {
  id: StaticFingerprintOS
  icon: string
  ttl: number
  winV4: number
  wscale: number
  ipidZero: boolean
  ephemeralRange: string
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
    ephemeralRange: '49152–65535',
    options: ['MSS', 'NOP', 'WS', 'NOP', 'NOP', 'SACKP'],
    optionCodes: '2-1-3-1-1-4',
  },
  {
    id: 'apple',
    icon: 'i-ph-apple-logo',
    ttl: 64,
    winV4: 65535,
    wscale: 6,
    ipidZero: true,
    ephemeralRange: '49152–65535',
    options: ['MSS', 'NOP', 'WS', 'NOP', 'NOP', 'TS', 'SACKP', 'EOL', 'EOL'],
    optionCodes: '2-1-3-1-1-8-4-0-0',
  },
  {
    id: 'linux',
    icon: 'i-ph-linux-logo',
    ttl: 64,
    winV4: 65535,
    wscale: 8,
    ipidZero: false,
    ephemeralRange: '32768–60999',
    options: ['MSS', 'SACKP', 'TS', 'NOP', 'WS'],
    optionCodes: '2-4-8-1-3',
  },
] as const

export const ADAPTIVE_MIRROR_FIELDS = [
  'ttl',
  'ipid',
  'dscp',
  'flowLabel',
  'options',
  'wscale',
  'timestamps',
  'ephemeral',
] as const

export function splitFingerprintProfile(value: string | null | undefined): {
  os: FingerprintOS
  network: FingerprintNetwork
} {
  const raw = value || 'off'
  if (raw === 'off') return { os: 'off', network: 'normal' }
  if (raw === 'adaptive') return { os: 'adaptive', network: 'passthrough' }
  if (raw === 'adaptive_wifi') return { os: 'adaptive', network: 'normal' }
  if (raw === 'adaptive_cellular') return { os: 'adaptive', network: 'cellular' }
  const cellular = raw.endsWith('_cellular')
  const base = cellular ? raw.slice(0, -'_cellular'.length) : raw
  const normalized =
    base === 'macos' || base === 'ios'
      ? 'apple'
      : base === 'android'
        ? 'linux'
        : base
  if (normalized === 'win11' || normalized === 'apple' || normalized === 'linux') {
    return { os: normalized, network: cellular ? 'cellular' : 'normal' }
  }
  return { os: 'off', network: 'normal' }
}

export function composeFingerprintProfile(
  os: FingerprintOS,
  network: FingerprintNetwork,
): FingerprintProfileValue {
  if (os === 'off') return 'off'
  if (os === 'adaptive') {
    if (network === 'cellular') return 'adaptive_cellular'
    if (network === 'normal') return 'adaptive_wifi'
    return 'adaptive'
  }
  return (network === 'cellular' ? `${os}_cellular` : os) as FingerprintProfileValue
}

export function profileMSS(network: FingerprintNetwork): { v4: number; v6: number } | null {
  if (network === 'passthrough') return null
  return network === 'cellular' ? { v4: 1360, v6: 1220 } : { v4: 1460, v6: 1440 }
}

export function profileJA4T(spec: FingerprintSpec, network: FingerprintNetwork): string {
  const resolved = profileMSS(network) ?? { v4: 1460, v6: 1440 }
  return `${spec.winV4}_${spec.optionCodes}_${resolved.v4}_${spec.wscale}`
}
