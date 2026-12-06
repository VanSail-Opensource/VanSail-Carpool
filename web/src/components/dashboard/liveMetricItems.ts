import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import { formatBytes } from '@/utils/format'

export interface BandwidthTile {
  key: 'download' | 'upload' | 'totalRate'
  icon: string
  labelKey: string
  value: string | null
  unit?: string
  hero?: boolean
}

export interface CapacityTile {
  key: 'activeConnections' | 'openConnections' | 'activeIps'
  icon: string
  labelKey: string
  value: string | null
  exceeded: boolean
}

type Translate = (key: string, params?: Record<string, string | number>) => string

function formatRateValue(bytes: number | undefined, t: Translate): { value: string | null; unit?: string } {
  if (bytes == null || !Number.isFinite(bytes) || bytes < 0) return { value: null }
  const [value, unit] = formatBytes(bytes).split(' ')
  return {
    value: value ?? null,
    unit: unit ? t('statistics.perSecond', { value: unit }) : undefined,
  }
}

export function buildBandwidthTiles(metrics: DeepReadonly<XNodeUserMetrics> | null, t: Translate): BandwidthTile[] {
  const down = formatRateValue(metrics?.downloadBytesPerSecond, t)
  const up = formatRateValue(metrics?.uploadBytesPerSecond, t)
  const totalBytes = metrics ? metrics.downloadBytesPerSecond + metrics.uploadBytesPerSecond : undefined
  const total = formatRateValue(totalBytes, t)
  return [
    { key: 'download', icon: 'i-ph-arrow-down', labelKey: 'xnode.download', value: down.value, unit: down.unit, hero: true },
    { key: 'upload', icon: 'i-ph-arrow-up', labelKey: 'xnode.upload', value: up.value, unit: up.unit, hero: true },
    { key: 'totalRate', icon: 'i-ph-arrows-left-right', labelKey: 'memberNodes.combinedRate', value: total.value, unit: total.unit },
  ]
}

export function buildCapacityTiles(metrics: DeepReadonly<XNodeUserMetrics> | null): CapacityTile[] {
  const reasons = metrics?.exceededReasons ?? []
  return [
    {
      key: 'activeConnections',
      icon: 'i-ph-lightning',
      labelKey: 'memberNodes.activeConnections',
      value: metrics ? String(metrics.connections) : null,
      exceeded: reasons.includes('global_connection_limit'),
    },
    {
      key: 'openConnections',
      icon: 'i-ph-plugs-connected',
      labelKey: 'memberNodes.openConnections',
      value: metrics?.totalConnections ?? null,
      exceeded: reasons.includes('global_established_connection_limit'),
    },
    {
      key: 'activeIps',
      icon: 'i-ph-devices',
      labelKey: 'memberNodes.activeIps',
      value: metrics ? String(metrics.activeIps) : null,
      exceeded: reasons.includes('global_active_ip_limit'),
    },
  ]
}
