import type { components } from './generated'
import { request } from './http'

export type AssistantOTP = components['schemas']['AIAssistedControlOTP']
export type AssistantToken = components['schemas']['AIAssistedControlToken']

const root = '/api/v1/me/ai-assisted-control'

export const aiAssistedControlApi = {
  issueCode: (name: string, signal?: AbortSignal) =>
    request<AssistantOTP>(root + '/otp', { method: 'POST', body: name ? { name } : {}, cache: 'no-store', signal }),
  listTokens: (signal?: AbortSignal) =>
    request<{ items: AssistantToken[] }>(root + '/tokens', { cache: 'no-store', signal }),
  revokeToken: (id: string, signal?: AbortSignal) =>
    request<void>(root + '/tokens/' + encodeURIComponent(id), { method: 'DELETE', cache: 'no-store', signal }),
}
