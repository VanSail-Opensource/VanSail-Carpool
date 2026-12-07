import { z } from 'zod'
import type { RoutingTemplate } from '@/api/xnodeMember'

export type MemberRoutingProtocol = 'http' | 'tls' | 'quic' | 'bittorrent'
export type MemberRoutingNetwork = 'tcp' | 'udp'

export const memberRoutingProtocols: readonly MemberRoutingProtocol[] = ['http', 'tls', 'quic', 'bittorrent']
export const memberRoutingNetworks: readonly MemberRoutingNetwork[] = ['tcp', 'udp']

export interface RoutingTemplateDraft {
  id: string
  name: string
  domainsText: string
  ipsText: string
  port: string
  networks: MemberRoutingNetwork[]
  protocols: MemberRoutingProtocol[]
}

const idPattern = /^[A-Za-z0-9_-]{1,48}$/
const portPattern = /^[0-9,-]+$/
const geositePattern = /^geosite:[A-Za-z0-9_!.-]+(?:@[A-Za-z0-9_!.-]+)*$/

function splitLines(raw: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim()
    if (!trimmed || seen.has(trimmed)) continue
    seen.add(trimmed)
    out.push(trimmed)
  }
  return out
}

function validPorts(value: string): boolean {
  if (!value) return true
  if (value.length > 128 || !portPattern.test(value)) return false
  const parts = value.split(',')
  if (parts.length > 32) return false
  for (const part of parts) {
    if (!part) return false
    const [a, b, extra] = part.split('-')
    if (extra !== undefined) return false
    const start = Number(a)
    if (!Number.isInteger(start) || start < 1 || start > 65535) return false
    if (b !== undefined) {
      const end = Number(b)
      if (!Number.isInteger(end) || end < start || end > 65535) return false
    }
  }
  return true
}

function validDomains(items: string[]): boolean {
  if (items.length > 256) return false
  let regexCount = 0
  for (const item of items) {
    if (/\s/.test(item)) return false
    const lower = item.toLowerCase()
    if (lower.startsWith('geoip:') || lower.startsWith('ext:')) return false
    if (lower.startsWith('regexp:')) {
      regexCount += 1
      if (regexCount > 16 || item.length > 256) return false
    } else if (lower.startsWith('geosite:')) {
      if (item.length > 128 || !geositePattern.test(item)) return false
    } else if (item.length > 253) {
      return false
    }
  }
  return true
}

const draftSchema = z.object({
  id: z.string().trim().refine(v => !v || idPattern.test(v), 'id'),
  name: z.string().trim().min(1, 'name').refine(v => [...v].length <= 64 && !/[\p{Cc}]/u.test(v), 'name'),
  port: z.string().trim().refine(validPorts, 'port'),
})

export function validateRoutingTemplateDraft(draft: RoutingTemplateDraft): {
  errors: Partial<Record<'id' | 'name' | 'domains' | 'ips' | 'port' | 'match', string>>
  match?: RoutingTemplate['match']
  id?: string
  name?: string
} {
  const errors: Partial<Record<'id' | 'name' | 'domains' | 'ips' | 'port' | 'match', string>> = {}
  const parsed = draftSchema.safeParse({ id: draft.id, name: draft.name, port: draft.port })
  if (!parsed.success) {
    for (const issue of parsed.error.issues) {
      const key = String(issue.path[0] ?? 'match') as keyof typeof errors
      errors[key] = issue.message
    }
  }
  const domain = splitLines(draft.domainsText)
  if (!validDomains(domain)) errors.domains = 'domains'
  const ip = splitLines(draft.ipsText)
  if (ip.length > 256 || ip.some(v => /\s/.test(v) || /^(?:geoip|ext):/i.test(v))) errors.ips = 'ips'
  const port = draft.port.trim()
  const network = draft.networks.filter(n => memberRoutingNetworks.includes(n))
  const protocol = draft.protocols.filter(p => memberRoutingProtocols.includes(p))
  if (!domain.length && !ip.length && !port && !network.length && !protocol.length) {
    errors.match = 'emptyMatch'
  }
  if (Object.keys(errors).length) return { errors }
  const match: RoutingTemplate['match'] = {}
  if (domain.length) match.domain = domain
  if (ip.length) match.ip = ip
  if (port) match.port = port
  if (network.length) match.network = network
  if (protocol.length) match.protocol = protocol
  return { errors, id: draft.id.trim() || undefined, name: draft.name.trim(), match }
}
