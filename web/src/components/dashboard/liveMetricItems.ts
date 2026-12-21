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

export type AbuseTierTone = 'emerald' | 'amber' | 'orange' | 'red' | 'darkred'

export interface AbuseTierMeta {
  tier: number
  score: number | null
  scoreText: string
  ratio: number
  tone: AbuseTierTone
  labelKey: string
  nodeName: string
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

const tierTones: readonly AbuseTierTone[] = ['emerald', 'amber', 'orange', 'red', 'darkred']

export function abuseTierMeta(score: number | null | undefined, tier: number | undefined, nodeName?: string): AbuseTierMeta {
  const clampedTier = Math.min(4, Math.max(0, Math.trunc(tier ?? 0)))
  const validScore = typeof score === 'number' && Number.isFinite(score) ? Math.min(1, Math.max(0, score)) : null
  return {
    tier: clampedTier,
    score: validScore,
    scoreText: validScore == null ? '—' : validScore.toFixed(2),
    ratio: validScore ?? 0,
    tone: tierTones[clampedTier] ?? 'emerald',
    labelKey: `advanced.abuseScore.tierLabels.${clampedTier}`,
    nodeName: nodeName ?? '',
  }
}
