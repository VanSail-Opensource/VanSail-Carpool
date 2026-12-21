# Frontend API

`advanced.ts` exposes signed human-only member endpoints for abuse logs, Advanced Features status/warning/enable/disable/network settings, and abuse score breakdowns, plus administrator abuse policy, events, override, per-user advanced status, and database storage-health clients.

`aiAssistedControl.ts` uses signed member requests to issue a one-time code, list token metadata and revoke individual tokens. All three requests bypass response snapshots and the HTTP cache.

`xnode.ts` exposes typed configuration deletion through the existing signed
administrator DELETE route. A 204 response has no body; 404 and protected-use
409 failures retain the row through the workspace error path.

`hourly.ts` declares owner-scoped hourly policy, offers, enrollment, daily usage
and consent contracts. Mutations preserve decimal-string accounting, policy
fingerprints, offer revisions and explicit idempotency keys; access changes
return existing durable operation receipts. Browser administration uses separate
typed policy/offer endpoints and never the generic settings writer.

`requestDeadline.ts` bounds finite requests across signing, transport and body
reads while composing caller cancellation. Routing/DIY reads and previews use
30 seconds; saves use 60 seconds around the backend's 45-second preparation
limit. Operation polling also has a deadline. Existing localized error paths and
idempotency keys handle retries after a missing reply. Streaming reads retain
their own lifetime. `requestDeadline.test.ts` covers stalls and cleanup in CI.

`comboControls.ts` reads active ownership and enabled squads, obtains early
activation eligibility, and submits owner-scoped idempotent switch/activation
commands. Its mutable state and quotes always bypass response snapshots.

- `purchaseAddons.ts` owns protected active-ride squad-addition quote and idempotent commit requests.
- `community.ts` owns canonical community membership checks and one-space Telegram invite requests.
- `displayCurrency.ts` owns the member display-currency preference and server-managed CNY/USD conversion-rate requests.

- `adminBilling.ts` owns the atomic administrator update for global Add TXB bounds.
- `browserAccess.ts` owns browser identity, access-link exchange, renewal/logout, and one-use Mini App handoffs with separate signing cookies and scope.
- `adminOperations.ts` owns aggregate user profiles and metrics, coupon grants/discards, entitlement and hourly controls, audited account actions, payment interventions, bulk extensions and operation resolution.
- `client.ts` exposes typed member and administrator API operations, including idempotent payment, subscription-revoke, refund, outbox-retry, and manual-maintenance commands, owned renewal controls, payment profiles, dashboard usage, and cached product statistics.
- `client.test.ts` covers client request behavior.
- `features.test.ts` verifies feature request construction.
- `generated.ts` contains the compact generated OpenAPI contract.
- `http.ts` provides authenticated HTTP and error handling primitives and records eligible responses through the session cache.
- HTTP expiry and onboarding notifications are bound to the identity that began the request. A delayed rejection from a previous account still reaches its caller but cannot suspend the current account's observers; snapshot invalidation alone does not suppress current authentication failures.
- `cache/README.md` specifies session isolation, snapshot restoration, invalidation, and member/admin preload coverage.
- `memberOperations.ts` exposes owner-scoped refund quotes, idempotent refund requests and durable operation receipt reads.
- `request-signing.ts` signs every protected request with Web Crypto or the audited pure-JS HMAC/SHA-256 fallback; it never sends an unsigned fallback.
- `request-signing.test.ts` covers signing, nonce behavior, and missing-Web-Crypto behavior.
- `types.ts` exports stable aliases over generated schema types, including payment-operation envelopes, compatibility connection snapshots, durable operation receipts, statistics snapshots, member mutation quotes, and typed squad profile read/write unions.

`preferences.ts` provides typed account preference and live group-tag clients.

`client.ts` verifies first-entry tokens via the signed /me/captcha endpoint. AuthState carries optional server-owned CAPTCHA state; caches and background preload suspend protected reads until verification.

`pm.ts` exposes typed admin moderation, topic repair and reference-only delivery reads, using existing signed requests and idempotency headers.

`subscription.ts` exposes live authenticated member subscription and native import links. These endpoints are excluded from persistent rendering snapshots; neither test-account credentials nor raw resolved configurations are returned.
- `ipLookup.ts` provides generated typed IP Lookup clients with fresh capability/receipt reads and quote-only cached report previews. Submission explicitly selects the signed action fields and excludes preview metadata; `ipLookup.test.ts` covers this strict transport shape for hosted CI.

- `ipLookupStream.ts` decodes bounded UTF-8 SSE frames through the ordinary signed request transport, supports JSON fallback and requires explicit completion.
- Both JSON fallback and completed SSE details must identify the requested IP before entering page state or triggering completion callbacks.
- `ipLookupStream.test.ts` covers split Unicode frames, refresh, JSON fallback, address mismatch and truncated streams in hosted CI.

- `usdt.ts` ? Typed dedicated admin endpoints using the existing signed request client.

`xnode.ts` exposes typed node administration and live metrics with nonpersistent secret/realtime reads.
Node command callers must supply their retained idempotency key explicitly; the transport cannot generate a new attempt during an ambiguous retry.

- `xnodeMember.ts` provides typed member metrics, routing and subscription APIs plus cookie-free public bearer metadata reads.

`adminAPITokens.ts` provides typed no-store browser management of administrator API credentials.

`firewall.ts` owns typed shared-ban reads and idempotent paid exact-IP exemptions. It preserves browser/member session separation through the existing request client.

`payg.ts` reads owner-scoped PAYG availability and minute-aligned 72-hour totals through the shared signed transport. It uses generated OpenAPI types and keeps responses out of persistent caches.

`usageBreakdown.ts` reads the generated all-mode `UsageBreakdown` contract through
the signed owner-session transport without persistent caching. The ordinary
generated shape validator is combined with `usageBreakdownValidation.ts` for
exact unsigned units, positive denominators, independent node/squad identities,
the combined 128-entry limit, combined/physical count bounds and both exact
cost-conservation equations. `hourlySquads` carries recorded attributed traffic
and charges; shared extra charges stay unallocated. Counts equal visible positives
when that metric has no omitted amount; positive omissions permit unknown extra
rows. Incompatible successful responses, including invented positive counts,
become the existing localized read error before entering chart state.
`usageBreakdown.test.ts` covers malformed units, inconsistent totals/counts and
large exact values. Older PAYG history remains a separate compatibility read.

- `pricing.ts`: Typed product modes and read-only owned renewal information.
- `pricingAnalysis.ts`: Bounded original forecasts, statistics, provider inputs and immediate administrator commands.
- `pricingExports.ts`: Scope-bound sensitive-export authorization and cancellable direct ZIP streams.

- `forecasts.ts`: Administrator-scoped user forecast projection and cursor-paginated per-user pricing contracts.

Generated API compatibility regression: `openapiContract.test.ts`.
`openapiInputBoundaries.test.ts` validates source-contract callback composition,
provider-owned rails, exact amount limits, nullable values, partial settings,
receipt authentication and error recovery, and required response descriptions.
Its bounded schema helper evaluates `allOf`, `anyOf`, and `oneOf` branches
independently against the original input so Zod's object-intersection merging
cannot suppress an `additionalProperties: false` rejection.
`xnodeInputBoundaries.test.ts` verifies exact editable node fields, redirect-only
DNS, plural DDNS bindings and bounded DDNS timing values, including rejection of
retired multiplier, resolver and active-IP telemetry inputs.

- `pricingReads.ts`: Bounds concurrent optional analytical dataset reads to three, with abortable admission; commerce requests keep their independent transport.

`features.ts` owns typed activity, coupon, affiliate, onboarding, and administration requests.

`xnode.ts` exposes group deletion and derived admin eligibility without caching membership.

`memberConnections.ts` owns private observation paging and single-IP grants.


`hourly.ts` uses generated OpenAPI schemas for owner-only hourly enrollment, explicit extra-credit consent, and independent browser administrator policy/offer CAS requests. Large integer units remain decimal strings.

`xnodeMember.test.ts` covers cookie-free public bearer reads, status-preserving
errors without session-expiry events, caller cancellation and the 30-second
transport/body deadline. Public reads never enter the signed session transport.

Public metadata uses `contracts/responses.ts` before returning any 2xx body.
Malformed required shapes become a retryable read failure without entering Vue
state; validation stores neither bearer tokens nor response payloads.

`httpIdentity.test.ts` verifies that late JSON, blob, stream and response errors from a previous session cannot expire or redirect the current account.

A rejected protected member GET can notify the active Mini App session store when the server reports a missing or invalid session signature or an expired login. The transport rejects the original request and drops a successful member read that finishes after an identity change. Authentication, admin and bearer endpoints, and mutations retain their own error handling.
