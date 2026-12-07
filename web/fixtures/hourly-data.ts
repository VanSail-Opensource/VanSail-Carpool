import type { HourlyAccountView, HourlyEnrollment, HourlyPolicySnapshot, HourlyOffer } from '@/api/hourly'
import type { SquadProduct } from '@/api/types'
import { txbInputFromMinor } from '@/utils/format'
export const hourlyMoney = (minor: string) => ({ currency: 'TXB' as const, minor, display: `${txbInputFromMinor(minor)} TXB` })
type FixtureOffer = HourlyOffer
export function hourlyFixture(params: URLSearchParams): { view: HourlyAccountView; policy: HourlyPolicySnapshot; squads: SquadProduct[]; offers: HourlyOffer[] } {
  const now = new Date().toISOString()
  const boundary = new Date(Math.floor(Date.now() / 3600000) * 3600000 + 3600000).toISOString()
  // `capacity` hides every free seat. `capacity-preparing` additionally models a
  // preparing enrollment whose next paid hour continues while a new activation
  // would be refused (shared stock, outcome 5).
  const capacity = params.has('capacity') || params.has('capacity-preparing')
  const offerHours = params.has('offer-hours') ? [24, 72, 0] : [0, 0, 0]
  const policy: HourlyPolicySnapshot = { version: 'fixture-policy-1', policy: { salesEnabled: !params.has('paused'), activationHours: 168 } }
  const effectiveHours = (index: number): number => offerHours[index] || policy.policy.activationHours
  const squads: SquadProduct[] = params.has('empty') ? [] : ['Tokyo Direct', 'Singapore Transit', 'Frankfurt'].map((name, index) => ({
    id: `squad-${index}`, groupId: `group-${index}`, name, description: '', features: [], billingMode: 'combo',
    profile: { type: 'international_network', portMbps: 1000, countryCode: ['JP', 'SG', 'DE'][index], upstreamCarriers: [] },
    paygPrice: hourlyMoney('100'), price: hourlyMoney('0'), visible: true, upstreamPresent: true,
    stockHeldByCurrentUser: false, stockLimit: 100, stockRemaining: capacity ? 0 : 80, activationRequired: params.has('activation') && index === 0, dedicatedIp: params.has('dedicated') && index === 0,
    accessibleNodes: [], createdAt: now, updatedAt: now,
  }))
  // The admin catalog lists Charge by traffic squads too; the hourly offer
  // editor must filter them out. Keep them out of the member hourly view, as
  // the server does.
  const paygSquad: SquadProduct = {
    id: 'squad-payg', groupId: 'group-payg', name: 'Metered Traffic', description: '', features: [], billingMode: 'payg',
    profile: { type: 'broadband', isp: 'Fixture ISP', portMbps: 1000, dynamic: false, location: 'United States' },
    paygPrice: hourlyMoney('100'), price: hourlyMoney('0'), visible: true, upstreamPresent: true,
    stockHeldByCurrentUser: false, stockLimit: 100, stockRemaining: 80, activationRequired: false, dedicatedIp: false,
    accessibleNodes: [], createdAt: now, updatedAt: now,
  }
  const adminSquads: SquadProduct[] = params.has('admin') ? [...squads, paygSquad] : squads
  const offers: FixtureOffer[] = squads.map((squad, index) => ({
    groupId: squad.groupId, enabled: true, hourlyPrice: hourlyMoney(String((index + 1) * 5)), revision: '1', createdAt: now, updatedAt: now,
    requiredHours: offerHours[index] ?? 0,
  }))
  const enrollmentStatus: HourlyEnrollment['status'] = params.has('suspended') ? 'funding_suspended' : params.has('capacity-preparing') ? 'preparing' : 'active'
  const enrollment = (groupId: string): HourlyEnrollment => ({ id: `enrollment-${groupId}`, groupId, status: enrollmentStatus, activatedAt: now, paidThrough: boundary, disabledAt: null, cooldownUntil: null, createdAt: now, updatedAt: now })
  const first = params.has('first')
  const view: HourlyAccountView = {
    policy, balance: hourlyMoney('100000'), legacyBlocked: params.has('legacy'),
    squads: squads.map((squad, index) => ({ squad, offer: offers[index]!, enrollment: !first && index === 0 && (params.has('active') || params.has('suspended') || params.has('capacity-preparing')) ? enrollment(squad.groupId) : null, ready: !params.has('incompatible') && !capacity, reasonCode: params.has('incompatible') ? 'agent_incompatible' : capacity ? 'capacity' : '', cooldownUntil: null, requiredBalance: hourlyMoney(String((index + 1) * 5 * effectiveHours(index))) })),
  }
  return { view, policy, squads: adminSquads, offers }
}
