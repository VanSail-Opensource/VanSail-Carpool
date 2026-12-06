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
  raw: number | null
}

export type CapacityLevel = 'safe' | 'warn' | 'critical'

export interface CapacityTile {
  key: 'activeConnections' | 'openConnections' | 'activeIps'
  icon: string
  labelKey: string
  value: string | null
  numeric: number | null
  limit: number
  ratio: number
  percent: number | null
  level: CapacityLevel
  exceeded: boolean
}

type Translate = (key: string, params?: Record<string, string | number>) => string

function finiteRate(value: number | undefined): number | null {
  return value != null && Number.isFinite(value) && value >= 0 ? value : null
}

function formatRateValue(bytes: number | null, t: Translate): { value: string | null; unit?: string } {
  if (bytes == null) return { value: null }
  const [value, unit] = formatBytes(bytes).split(' ')
  return {
    value: value ?? null,
    unit: unit ? t('statistics.perSecond', { value: unit }) : undefined,
  }
}

export function buildBandwidthTiles(metrics: DeepReadonly<XNodeUserMetrics> | null, t: Translate): BandwidthTile[] {
  const download = finiteRate(metrics?.downloadBytesPerSecond)
  const upload = finiteRate(metrics?.uploadBytesPerSecond)
  const total = download == null || upload == null ? null : download + upload
  const down = formatRateValue(download, t)
  const up = formatRateValue(upload, t)
  const combined = formatRateValue(total, t)
  return [
    { key: 'download', icon: 'i-ph-arrow-down', labelKey: 'xnode.download', value: down.value, unit: down.unit, hero: true, raw: download },
    { key: 'upload', icon: 'i-ph-arrow-up', labelKey: 'xnode.upload', value: up.value, unit: up.unit, hero: true, raw: upload },
    { key: 'totalRate', icon: 'i-ph-arrows-left-right', labelKey: 'memberNodes.combinedRate', value: combined.value, unit: combined.unit, raw: total },
  ]
}

function countLimit(value: number | undefined): number {
  return value != null && Number.isInteger(value) && value > 0 ? value : 0
}

function ratio(value: number | null, limit: number): number {
  if (value == null || limit <= 0 || !Number.isFinite(value)) return 0
  return Math.min(1, Math.max(0, value / limit))
}

function percent(value: number | null, limit: number): number | null {
  if (value == null || limit <= 0 || !Number.isFinite(value)) return null
  return Math.round(Math.min(1, Math.max(0, value / limit)) * 100)
}

function capacityLevel(value: number | null, limit: number, exceeded: boolean): CapacityLevel {
  if (limit <= 0 || value == null) return 'safe'
  if (exceeded || value >= limit * 0.9) return 'critical'
  if (value >= limit * 0.6) return 'warn'
  return 'safe'
}

function openConnectionCount(raw: string | null | undefined): number | null {
  if (raw == null) return null
  const parsed = Number(raw)
  return Number.isFinite(parsed) && parsed >= 0 ? parsed : null
}

export function buildCapacityTiles(metrics: DeepReadonly<XNodeUserMetrics> | null): CapacityTile[] {
  const reasons = metrics?.exceededReasons ?? []
  const active = metrics?.connections ?? null
  const open = openConnectionCount(metrics?.totalConnections)
  const ips = metrics?.activeLeases ?? metrics?.activeIps ?? null
  const activeLimit = countLimit(metrics?.connectionLimit)
  const openLimit = countLimit(metrics?.establishedConnectionLimit)
  const ipLimit = countLimit(metrics?.activeIpLimit)
  return [
    {
      key: 'activeConnections',
      icon: 'i-ph-lightning',
      labelKey: 'memberNodes.activeConnections',
      value: active == null ? null : String(active),
      numeric: active,
      limit: activeLimit,
      ratio: ratio(active, activeLimit),
      percent: percent(active, activeLimit),
      level: capacityLevel(active, activeLimit, reasons.includes('global_connection_limit') || (activeLimit > 0 && active != null && active > activeLimit)),
      exceeded: reasons.includes('global_connection_limit') || (activeLimit > 0 && active != null && active > activeLimit),
    },
    {
      key: 'openConnections',
      icon: 'i-ph-plugs-connected',
      labelKey: 'memberNodes.openConnections',
      value: metrics?.totalConnections ?? null,
      numeric: open,
      limit: openLimit,
      ratio: ratio(open, openLimit),
      percent: percent(open, openLimit),
      level: capacityLevel(open, openLimit, reasons.includes('global_established_connection_limit') || (openLimit > 0 && open != null && open > openLimit)),
      exceeded: reasons.includes('global_established_connection_limit') || (openLimit > 0 && open != null && open > openLimit),
    },
    {
      key: 'activeIps',
      icon: 'i-ph-devices',
      labelKey: 'memberNodes.activeIps',
      value: ips == null ? null : String(ips),
      numeric: ips,
      limit: ipLimit,
      ratio: ratio(ips, ipLimit),
      percent: percent(ips, ipLimit),
      level: capacityLevel(ips, ipLimit, reasons.includes('global_active_ip_limit') || (ipLimit > 0 && ips != null && ips > ipLimit)),
      exceeded: reasons.includes('global_active_ip_limit') || (ipLimit > 0 && ips != null && ips > ipLimit),
    },
  ]
}
