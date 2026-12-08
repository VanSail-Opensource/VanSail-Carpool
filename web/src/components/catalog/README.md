# Catalog components

Explore offers Charge by traffic and Charge by hour. Fixed-term purchase screens,
their drafts and their checkout-only helpers are retired. Existing owners keep
Home renewal/refund controls and the Settings add-squad flow. The shared squad
and coupon components below remain in those supported flows.

- `CatalogExperience.vue` lazily selects `PAYGPage.vue` or
  `../hourly/HourlyPage.vue`, defaults to PAYG and emits one selection haptic
  per actual change. It keeps an accessible `sr-only` heading and pairs the
  sliding spring mode pill with `ExploreModeHero.vue` (a fixed-height animated
  hero transition strip with simplified billing copy, highlighting unlimited
  traffic on Charge by hour). Visited panes stay mounted so filter selection
  and live operations survive tab switches without skeleton flashes.
  `CatalogExperience.test.ts` covers mode switching and independent lazy
  loading. `catalogPages.ts` provides shared import identities for mounting and
  optional preloading. After mount, one idle callback warms both page chunks;
  it skips hidden documents, Data Saver and 2G connections, and cancels pending
  scheduling on disposal. Demo code warms on trigger hover or keyboard focus
  and is mounted only when requested. The mode selector and demonstration
  trigger share one non-wrapping row; below 560px the trigger collapses to a
  44px icon pill with localized accessible name beside the billing mode labels.
- `CatalogFilterBar.vue` and `catalogFilter.ts` render a scrollable profile-type
  filter pill strip with dynamic edge overflow fades, a tab-scoped spring active
  indicator, and per-type counts whenever a catalog pane has two or more
  distinct network profile types.
- `CatalogChunkState.vue` loads each selected pane or demonstration independently with a structural summary-plus-grid skeleton. An explicit retry restores failed local styles and requests the same module in the open document. Switching modes discards late responses and leaves the tab bar available.
- `BillingDemo.vue` opens from the current mode's icon-led demonstration button.
  It composes `TrafficBillingScene.vue` or `HourlyBillingScene.vue` as a persistent
  mock interface with animated, semantic two-dimensional usage graphs, driven by the
  player's visibility-aware clock. Animated scene updates are capped at 30 per second
  even on high-refresh screens; captions and chapter controls update when their
  content changes. Nine traffic and six hourly chapters each last 3.2 seconds. The pure
  synthetic presentation functions in `billingDemo.ts` interpolate usage while
  keeping wallet debits discrete at their purchase boundaries. The shared
  `useIllustrationPlayback` owns seek, pause/resume, replay, chapter selection,
  visibility suspension and frame disposal. `DemoTransport.vue` provides a Nuxt UI
  keyboard-accessible seek bar and icon chapters. The films show changing values
  and controls directly, without mandatory click cues. Reduced motion
  displays completed manual chapter states without scheduling an animation loop.
  Nuxt UI's modal owns focus, dismissal and accessible naming; each chapter has a
  short localized caption, three compact icon points and one brief detail. The
  continuous counters never become live announcements. Demo state never enters
  account caches or calls a write API. `billingDemo.test.ts` protects the example
  purchase, reconnection, consent, non-refund and midnight boundaries in hosted CI.
  Example prices remain explicitly illustrative, and all copy lives in
  `locales/*/payg.json` under `payg.demo`.
- `PAYGPage.vue` polls owner-scoped availability through the shared
  subscription-data lifecycle. It leads with `PAYGSummary.vue`: the rolling
  72-hour data delivered, recorded spending, ready-squad count, and current
  balance without duplicate recharge actions, plus a “pay only for data you
  use” value line and 100 MiB/1 GiB rule summary. Authoritative accounting
  remains unchanged. `PAYGPage.test.ts` covers loading, empty results and
  retained inventory after a failed refresh.
- `PAYGSquadCard.vue` adds per-GiB pricing, availability, a proportional 72h
  traffic share hairline, divided traffic/spending telemetry, and a short
  positive traffic delta when a poll shows new usage. Changed traffic, spending
  and price values settle in place; reduced motion removes the tick and pulse
  transitions.
- `PAYGStatusDot.vue` exposes localized availability and an actionable
  one-sentence explanation through a keyboard/touch popover with a 44px hit
  target.
- `CatalogSquadStep.vue` passes active-term add-squad selections to
  `SquadSelector.vue`, which composes `SquadPricingTable.vue` (aligned CSS
  grid) and `SquadPricingCard.vue`. `CatalogSquadStep.test.ts` and
  `SquadSelector.test.ts` cover prepared ordering, type groups and events.
- `SquadPricingCard.vue` renders profile facts and keyboard-accessible selection;
  PAYG and hourly use its informational variant. `SquadPricingCard.test.ts` covers profile
  types, absent profiles/nodes, hidden node names and ordered features.
- `SquadFeatures.vue` shows administrator-authored icon/title/detail rows in
  saved order through the allowlisted icon map.
- `catalogSquadPresentation.ts` orders candidates within type groups and
  preserves included/stock-held eligibility. `catalogSquadPresentation.test.ts`
  covers stable catalog order, profile grouping, included/full placement and
  stock held by the current member.
- `useCatalogSquadPresentation.ts` derives member ordering from current catalog
  data without requesting administrator-only composition statistics. The retired
  composition/share ranking and its never-populated featured badge are removed.
- `CatalogCouponStep.vue` selects an eligible wallet grant, redeems a new code
  and confirms permitted grant discards in the add-squad flow. Redemption and
  commit retry identities remain in their owning composables.
- `SquadActivationDialog.vue` collects memory-only codes for selected gated
  squads and hourly activation, with a password-visibility toggle, vertical
  swipe lock, BackButton support, busy/error handling and Enter submission.

Cards omit individual node names and legacy traffic multipliers. Feature text is
escaped Vue text; no application Markdown parser is involved. Explore cards use
an aligned, responsive desktop grid and one column on narrow screens. The title
and price have independent header columns; long names wrap, facts use compact
icon rows, and the activity/action area stays at the bottom of each card. This
keeps row order consistent with keyboard and reading order. The 140ms mode
entrance is interruptible and disabled by reduced-motion preferences.

`TrafficUsageGraph.vue` draws upload/download totals and consumed/prepaid segments for two binary-GB blocks. It takes synthetic values and the shared clock; it never schedules timers, reads accounts or sends requests.

The traffic demonstration follows native block accounting: 100 MiB of usage in
the rolling 72-hour window triggers the first binary 1 GiB block, additional
usage buys whole blocks, a reconnect retains unexpired credit, and unused
credit expires 72 hours after the latest purchase without an idle debit. Funding, per-node credit and Usage Breakdown are separate short chapters.
The hourly demonstration covers minimum-duration prepayment, unlimited speed/traffic during paid hours, hourly renewal (including when idle), voluntary disable without a prepaid-time refund, and clean expiry suspension on insufficient balance. Eligible members can re-enable immediately with fresh consent and a new upfront charge. These visuals explain the
server rules; they never calculate a member quote or authorize access.

Hidden PAYG squads are omitted from Explore/subscription output while server
totals preserve consumption. Client presentation never substitutes for server
authorization, settlement or owned fixed-term renewal eligibility.
