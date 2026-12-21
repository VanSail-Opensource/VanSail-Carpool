# Dashboard components

`MemberMetricValue.vue` transitions changed live numeric values vertically by direction (up for increases, down for decreases) in one accessible DOM node without estimating intermediate usage. `MemberMetricValue.test.ts` covers directional motion and cancellation; `MemberLiveValues.test.ts` covers fresh, unavailable, and active-lease counts.

`AbuseScoreTile.vue` renders the member's peak fleet abuse score, tier badge, and navigation trigger to `/abuse-logs`.

`EntitlementSummary.vue` labels retained purchases as grandfathered fixed-term
benefits and keeps their existing renewal and paid-successor controls reachable.

Purchase actions retain automatic renewal and eligible refunds. Manual and
automatic paid reset controls are retired. The dashboard shows usage
facts without purchase entrances; legacy Home add-on query links redirect to
Settings. This keeps dashboard actions separate from subscription settings.

- `UserHome.vue` composes Home in one balance-first flow (`max-width: 1080px` with a balanced two-column `.home-layout__columns` grid above `900px`, single-column mobile-first stack below, empty `.home-alerts` collapsed, full-span cards when odd rows occur, and compositor `home-card-enter` reveal under `prefers-reduced-motion: no-preference`). Ordered active squad labels arrive in its owner-scoped dashboard response, and usage summaries carry node labels and country metadata. Home no longer fetches the full Explore catalog or persists duplicate squad data. Retired traffic multiplier metadata remains constant 1 only for API compatibility and is not displayed.
- `BalanceHero.vue` opens the real funding sheet from Home and refetches a provider-returned reissue order before prepopulating it; `SubscriptionPanel.vue` is mounted directly on `UserHome.vue` when the member has access, presenting the active URL, mobile Connections/Revoke actions, and a subscription-details button to navigate to `/subscription` via Vue Router (`SubscriptionPanel.test.ts` verifies navigation without document reloads; desktop sidebar keeps Connections and Home `?revoke=1`). Otherwise `AddBalanceGuide.vue` shows a localized animated icon guide that opens the same funding sheet, and `BalanceHero` hides its own action so the guide owns the only Add Balance button. The guide's two billing-mode rows animate in with a staggered reveal and a looping icon pulse/ring, state their advantage (no commitment for Charge by traffic; stop anytime for Charge by hour), and fall back to static rows under reduced motion. The sidebar's Subscription/Connections/Revoke children follow the same access gate.

`UsagePanel.vue` retains the legacy quota meter and stale-data disclosure. The old per-node breakdown bar and reset controls are retired; detailed traffic belongs to Usage Breakdown.
- `HomePreferences.vue` is the compact new-user preferences strip on Home, rendered only for a non-administrator member without combo access or a positive balance: a centered inline `LanguageControl.vue` · `CurrencyControl.vue` group without the Settings row labels, placed below `AddBalanceGuide.vue`. It exposes a localized group name for assistive technology, keeps 44px controls that wrap at 390px, and removes its short fade under reduced motion. Members with access keep the labelled rows in Settings.
- `ComingSoonLinks.vue` preserves mobile Around TX actions through Vue Router without native document links. AI assisted control is always available; paid community tools require an opted-in entrance preference and a server-confirmed valid combo. The desktop sidebar carries the same entry rules.
- `ComingSoonLinks.test.ts` verifies every member-tool action reaches its route while keeping the launch document URL unchanged. The retired member TX Statistics action is absent; administrator statistics stay in the browser console.
- `UsagePanel.test.ts` verifies stale upstream data disclosure.
- `EntitlementSummary.test.ts` covers active, queued, and absent combos.

Queued cancellation consent is tied to the reviewed purchase ID. A replacement
closes the dialog and retires older completion/error callbacks; cancellation
failures remain visible inside the confirmation dialog for an explicit retry.

Dashboard controls distinguish copy, open, navigation, retry, confirmation, and destructive intents. Automatic renewal switches emit selection feedback only when their controlled value changes.

Language and currency controls appear on Settings for members with access. New
users without access configure them from the compact Home strip
(`HomePreferences.vue`) below the add-balance guide. Paid tools in mobile Around TX
additionally require the persisted entrance preference; AI assisted control stays available.

The IP Lookup entrance in `ComingSoonLinks.vue` remains available to members with positive balance or an active combo when the feature is enabled; it uses its own availability gate rather than the paid community preference.

`MemberLiveMetrics.vue` renders on `UserHome.vue` for all members (fixed-term, PAYG, pay-by-hour, and unactivated zero-balance accounts), polling owner-scoped, memory-only metrics every five seconds while visible, with incomplete-node warnings, pending block-delay countdowns, and localized limitation reasons. `MemberLiveValues.vue` and `liveMetricItems.ts` display download/upload/combined bandwidth alongside traffic-active connections, established connections, and active lease counts (`activeLeases` with `activeIps` fallback) using a container-query grid.

`MemberLiveValues.vue` composes a compact throughput strip (`LiveThroughput.vue`)
with the connection and active-IP limit rows. The strip keeps the three rate
values on one hairline surface with directional vertical value animations and no
sparkline graph or separate delta chips; the online status dot breathes unless
reduced motion is requested. When the agent supplies admission limits, each
count renders as a labelled progress row (`value / limit`) with `MemberMetricValue.vue`
and a percentage chip: accent below 60%, warning from 60% to 89%, and danger from
90% or when the server reports exceedance. Without limits the counts collapse into
a quiet three-column list. First observations and hidden pages stay static. Labels
and counts wrap on narrow panels. Total counts are decimal strings; missing totals
from older or unavailable agents remain unknown. `memberActivity.ts` projects the server's
expiring status: a fresh open flow is online even with zero sampled activity;
offline requires complete fresh coverage reporting no open flows.

`LimitCountdown.vue` renders the backend limit countdown when one exists: a
growing warning bar until new connections pause, or a draining success bar until
the temporary block releases. It ticks locally between polls and restarts from
the server value on every fresh observation; reduced motion keeps the bar static
while the seconds remain current.

New members without any access see `NewUserJourney.vue` below the animated
`AddBalanceGuide.vue`: three staggered steps (add balance, choose a squad,
connect) with a pulsing current step and an Explore plans action. The live
usage card is intentionally not mounted for them; it appears with member access
when there is traffic and admission data to show. The journey,
the guide's billing-mode reveal and the live status dot are all disabled under
reduced motion. The shell's durable paid-traffic evidence, not the current
wallet balance, decides who still counts as new.

`memberActivity.ts` projects native observation status using the server-relative lifetime from `fetchedAt` to `activityExpiresAt`, measured from request start with the browser's monotonic clock. Network time only shortens freshness; focus and visibility changes invalidate the prior observation until a new poll succeeds. `MemberLiveMetrics.vue` emits fresh activity, retires stale rates, and clears status on errors/unmount. `UserHome.vue` passes that status to `UsagePanel.vue`; the legacy onlineAt field no longer controls the native badge. `memberActivity.test.ts` and `MemberLiveMetrics.test.ts` cover expiry, failed or invalid timestamps, slow responses, and visibility invalidation.
`useDashboard` and `EntitlementSummary.vue` revalidate cached purchases at validity boundaries and on visibility/focus refresh. Expired predecessors disappear immediately while successor discovery refreshes quietly; display state never changes settlement records.

- `EntitlementSummary.vue` renders the active combo directly and keeps queued purchase controls; member usage forecasts are not requested.

Active purchase controls: `AutoRenewalControl.vue`, `PurchaseActions.vue` and `RideSummaryFace.vue`. Detailed traffic and spending use `UsageBreakdownPanel.vue`; the isolated old node-usage chart/controller are retired.

`UserHome.vue` composes `UsageBreakdownPanel.vue` only after the member has a
positive balance or a server-confirmed active combo; a member with neither sees
the add-balance guide and AI assisted control invitation instead of Subscription, live usage,
usage breakdown and entitlement sections. Around TX retains AI assisted control. The limit-based `UsagePanel.vue` meter is
narrower still: it renders only for an active fixed-term combo whose
`trafficLimitBytes` is positive, because a pay-as-you-go-only account has no
meaningful limit percentage. The existing no-statistics empty state stays for
combo holders who have not received a statistics snapshot yet. The panel reuses the visibility-aware
`useSubscriptionData` lifecycle for the owner-only
`GET /api/v1/usage/breakdown`. It may restore a validated session snapshot up to
60 seconds old while a no-cache read revalidates it. It retains an existing snapshot on read failure and
shows only the chart, totals, metric tabs and stale warning; descriptive coverage,
gap, truncation and cost-provenance prose was removed at the member's request.

Earlier Chrome DevTools inspection before named hourly attribution covered EN/Chinese, 390px/1440px,
dark/light, loading, empty, single-node, errors/retry, coverage gaps, capped nodes,
unallocated/hourly costs and large fractional totals. Twenty rapid metric clicks
retained the same SVG, shared node paths, dimensions and distinct node colors.
Keyboard metric/legend selection worked; browser mode emitted no Telegram calls.
The zero-balance Home fixture now shows the add-balance guide and no product
entrances; a zero-balance active combo and a positive-balance inactive combo still
show them. No local automated suites were run; hosted regressions provide
execution coverage.

`UsageBreakdownPanel.vue` places the traffic/cost control immediately beside its
title when its panel is at least 24rem wide through
`UsageBreakdownMeasure.vue`, sharing the metric with the chart. Narrower panels
give the title a full row above the measure and refresh controls, preserving
readable words and the same focus order at 320px.
Standalone charts retain their own control. Legend entries are sorted by exact
descending shares for the selected measure, with stable identity tie-breaking
and unchanged colors across reordering.

`UsageBreakdownPie.vue` owns only metric selection and presentation. Traffic
includes all billing modes. Cost keeps recorded charges; the removed explanatory
notes are not needed to read the graph.
`usageBreakdownFormat.ts` rounds only displayed money, never calculation inputs.
`usageBreakdownFormat.test.ts` covers sub-minor disclosures and half-unit display
rounding while retaining the underlying rational value.

`usageBreakdownSegments.ts` preserves exact BigInt/rational totals across physical
nodes and hourly squads. Scoped `node:`/`hourly:` identities prevent collisions;
all named positive hourly rows remain visible below 1%. Small physical nodes and
combined capped omissions form Others; shared extra charges remain Unallocated.
Required `positiveEntries` controls visibility, including a single 100% entry;
Unallocated alone cannot invent attribution. Colors are assigned across both
kinds before metric filtering, with a bounded 256-ID
component-local registry for refreshes. The eight curated colors are followed by
deterministic mint-adjacent HSL colors, so any number of squads stays distinct
instead of repeating a palette entry. Stable accessors, IDs and 220px dimensions
keep one mounted SVG across measure switches. Both Unovis components tween a
visible switch over 320 ms; `useMotionPreferences().reducedMotion` forces
duration 0, and a measure that hides the chart renders at duration 0 so
re-showing settles from a stable measured size instead of a zero-width arc.

`usageBreakdownSegments.test.ts` covers exact conservation, large/fractional costs,
combined counts, identity collisions, named small/idle/ended squads, shared extras,
grouping, unallocated-only costs and stable bounded colors.
The response boundary requires exact visible positive counts when that measure
has no omitted amount; positive omissions allow only a conservative lower bound.
`usage-breakdown-audit.html?unallocated&invalid-positive-count` demonstrates
rejection of invented attribution before any chart can render.
`UsageBreakdownPie.test.ts` checks twenty mode changes without remounting, the
320 ms visible-switch duration, zero duration under reduced motion and while a
measure hides the chart, tiny positive percentages and browser
feedback isolation. Browser fixtures exercise the real Unovis implementation.

Chrome DevTools checked the final hourly graph at 1440px/light/English and
390px/dark/Chinese, with screenshots inspected. Single hourly/physical entries
showed 100% in both measures; named hourly shares below 0.1% remained visible.
Mixed `node:tokyo`/`hourly:tokyo` selection survived metric changes with one read
and no browser haptics. Idle squads showed 0 B traffic and 100% cost; ended squads
remained visible. The combined 64-node/64-squad cap retained 64 hourly legends,
Others and exact totals including omissions (135 B traffic/133 minor cost); large known cost
remained exactly 18014398509481993 minor units. Twelve-second loading disabled
Refresh until population. Empty measures, localized 503 recovery, failed-refresh
snapshot/stale retention, invalid-rational rejection and Unallocated-only hiding
passed. Mobile had no horizontal overflow and targets were at least 44px.
Fresh console checks were clear; intercepted mock fetch/XHR made no actual
failing requests. Checks interrupted by HMR were repeated after files stabilized.
The final count guard rejected an invented Unallocated-only positive count at
1440px/English without a chart, while valid idle cost remained 100% at 390px/Chinese.

Purchase changes close a refund dialog and invalidate pending quote/renewal/operation projections. An earlier read cannot undo a confirmed automatic-renewal update.

`renewalPricing.ts` projects retained contract/quote evidence for the renewal
preview, with expiry and cross-response gross-price consistency checks.
`renewalPricing.test.ts` covers contract binding, legacy terms, superseded quotes,
health deferral and the exact expiry boundary. The server's gross/discount/net
response remains intact; a gross quote is never presented as the final debit.
`AutoRenewalControl.vue` refreshes both reads on open/retry, retires earlier
pricing requests on close or purchase change, and expires the visible preview.
Prepared prices describe a future preview; current settlement admission remains
server-owned. Retired per-node Home chart and checkout-block locale keys were
removed after verifying no source references remain.

`SubscriptionPanel.test.ts` covers replacement of a subscription credential:
old asynchronous copy feedback and open revoke consent are retired together.

Home and its statically imported components share the preloaded route chunk graph.
`UsageBreakdownPanel.vue` restores a one-minute, account-scoped display snapshot
with exact-unit validation, then always fetches fresh data; refresh/error indicators
remain visible. `MemberLiveMetrics.vue` retains live polling and expiry checks so
preloading never revives an expired online status. Funding-sheet capabilities are
loaded only when requested and are excluded from session snapshots.
