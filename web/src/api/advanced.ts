import type { components } from './generated'
import { request } from './http'

type Schema = components['schemas']
export type AdvancedFeatureState = Schema['AdvancedFeatureState']
export type AbuseTierLogEntry = Schema['AbuseTierLogEntry']
export type MemberAbuseLogsView = Schema['MemberAbuseLogsView']
export type AbuseBreakdownView = Schema['AbuseBreakdownView']
export type StorageHealthSnapshot = Schema['StorageHealthSnapshot']
export type AbuseEventRecord = Schema['AbuseEventRecord']
export type TemplateValidationIssue = Schema['TemplateValidationIssue']

export interface WarningSessionResponse {
  warningToken: string
  minReadSeconds: number
  expiresAt: string
  warningAckVersion: number
}

export interface AdminUserAdvancedView {
  state: AdvancedFeatureState
  maxScore?: number | null
  maxTier?: number
  nodeName?: string
  logs: AbuseTierLogEntry[]
}

export const advancedApi = {
  abuseLogs: (signal?: AbortSignal) =>
    request<MemberAbuseLogsView>('/api/v1/me/abuse-logs', { cache: 'no-store', signal }),
  status: (signal?: AbortSignal) =>
    request<AdvancedFeatureState>('/api/v1/advanced/status', { cache: 'no-store', signal }),
  warningSession: () =>
    request<WarningSessionResponse>('/api/v1/advanced/warning-session', { method: 'POST', cache: 'no-store' }),
  enable: (warningToken: string) =>
    request<AdvancedFeatureState>('/api/v1/advanced/enable', { method: 'POST', body: { warningToken }, cache: 'no-store' }),
  disable: (key: string) =>
    request<AdvancedFeatureState>('/api/v1/advanced/disable', { method: 'POST', headers: { 'Idempotency-Key': key }, cache: 'no-store' }),
  updateNetwork: (fingerprintProfile: AdvancedFeatureState['fingerprintProfile'], eimNatEnabled: boolean) =>
    request<AdvancedFeatureState>('/api/v1/advanced/network', { method: 'PUT', body: { fingerprintProfile, eimNatEnabled }, cache: 'no-store' }),
  abuseBreakdown: (signal?: AbortSignal) =>
    request<AbuseBreakdownView>('/api/v1/advanced/abuse-score/breakdown', { cache: 'no-store', signal }),
}

export const adminAdvancedApi = {
  abusePolicy: (signal?: AbortSignal) =>
    request<Record<string, unknown>>('/api/v1/admin/xnode/abuse/policy', { cache: 'no-store', signal }),
  saveAbusePolicy: (policy: Record<string, unknown>) =>
    request<Record<string, unknown>>('/api/v1/admin/xnode/abuse/policy', { method: 'PUT', body: policy, cache: 'no-store' }),
  abuseOverride: (body: { userId: string; action: 'exempt' | 'deescalate' | 'unban' | 'reset'; reason: string; durationSeconds?: number }) =>
    request<{ ok: boolean }>('/api/v1/admin/xnode/abuse/override', { method: 'POST', body, cache: 'no-store' }),
  abuseEvents: (limit = 50, signal?: AbortSignal) =>
    request<{ events: AbuseEventRecord[] }>(`/api/v1/admin/xnode/abuse/events?limit=${encodeURIComponent(String(limit))}`, { cache: 'no-store', signal }),
  userAdvanced: (userId: string, signal?: AbortSignal) =>
    request<AdminUserAdvancedView>(`/api/v1/admin/users/${encodeURIComponent(userId)}/advanced`, { cache: 'no-store', signal }),
  resetUserAdvanced: (userId: string) =>
    request<AdvancedFeatureState>(`/api/v1/admin/users/${encodeURIComponent(userId)}/advanced/reset`, { method: 'POST', cache: 'no-store' }),
  clearUserCooldown: (userId: string) =>
    request<AdvancedFeatureState>(`/api/v1/admin/users/${encodeURIComponent(userId)}/advanced/clear-cooldown`, { method: 'POST', cache: 'no-store' }),
  storageHealth: (signal?: AbortSignal) =>
    request<StorageHealthSnapshot>('/api/v1/admin/database/storage-health', { cache: 'no-store', signal }),
}
