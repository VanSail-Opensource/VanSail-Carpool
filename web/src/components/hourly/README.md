# Hourly member access

`HourlyPage.vue` is the Charge by hour catalog entry. It composes `HourlySummary.vue` (active squads, available offers, unmetered badge, and minimum enable window without duplicating wallet totals), optional `CatalogFilterBar` when multiple profile types are present, an itemized prepayment quote card inside `ConfirmDialog`, background polling, and confirmed-action refreshes, while an error still offers a contextual retry.

`useHourly.ts` reads live owner-scoped state, retains request idempotency keys
across uncertain responses, tracks existing durable operation receipts, and
refreshes confirmed changes. Cached authenticated snapshots can populate the page
immediately, while `liveReady` confirms current terms before enabling controls.
`busy` includes that read barrier, and losing live confirmation retires an open
consent dialog rather than leaving an enabled confirmation whose write would be
ignored.

`hourlyHours.ts` exposes `hourlyRequiredHours(offer, fallback)` and
`hourlyActivationQuote(item, fallback)`: each offer's `requiredHours` (`0`
inherits the account-wide `activationHours`) computes the required upfront cost
for the minimum enable duration. The helper sits in its own module so
`HourlyPage.test.ts` can mock `useHourly` independently.

## Fixed-term blocking (outcome 8)

When the server reports `data.legacyBlocked` (active, activating or paid queued
fixed-term purchase), `HourlyPage.vue` renders `HourlyLegacyBlock.vue` instead of
notices and squad cards. The block renders a calm static lock panel
(`min-height: 13rem`) with eyebrow, concise copy (`hourly.legacyTitle`,
`hourly.legacyBlocked`, and `hourly.legacyDetail`), and zero ambient loops.
Cards and activation/disable mutations are blocked while `legacyBlocked` is set.

## Cards, stock, funding and regression coverage

`HourlySquadCard.vue` reuses the catalog `SquadPricingCard` presentation, adding
an enrolled card highlight, localized status badge, concise paid-through and
hourly renewal facts (or prepay requirement before activation), activation
eligibility, and capacity continuity. Enable and disable are explicit labelled
buttons with the squad name in their accessible label; an active squad shows a
neutral stop action, while an eligible offer shows one primary purchase action.
`HourlyPage.vue` uses a card-grid skeleton aligned with the squad grid and one
concise billing note at the bottom; card entrance, confirmation dim/veil, and
`HourlyMoment.vue` toast animations respect `prefers-reduced-motion`.

A successful activation mounts `HourlyMoment.vue` in its `acquired` tone: one
short, non-blocking glass receipt with a seal, a finite hover/focus-pausable
auto-dismiss bar, and a card sweep/glow. It states the prepaid hours, the exact
amount and unmetered traffic, then removes itself. The acknowledgement is driven
by the settled operation receipt, not the queued request and emits the Telegram
success haptic; reduced motion keeps a static receipt for a shorter beat and
disables sweeps, glow, and the countdown bar.

Opening the disable confirmation dims that card while `HourlyDisableDialog.vue` presents a calm, scoped stop-access confirmation modal summarizing the active `paidThrough` window, what stops immediately, and the non-refundable prepaid terms (`hourly.disableAsk`, `hourly.disableForfeit`, `hourly.disableImmediate`, `hourly.disableSettled`, `hourly.disableWarning`), wired with `useTelegramBackButton` and `useTelegramVerticalSwipeLock`.
A settled disable mounts `HourlyMoment.vue` in its `released` tone with a dismiss button and accessible `role="status"` announcement, while the card stays desaturated briefly and a warning haptic marks the stop.

When `reasonCode === "capacity"` (shared hourly/fixed-term seat stock is full),
cards show the localized refusal reason, while existing `active` or `preparing`
enrollments explain via `capacityContinuity` that paid renewals continue. A
`funding_suspended` enrollment surfaces `fundingSuspendedTitle` /
`fundingSuspendedBody` in `HourlyPage.vue` so members know to top up and
re-enable the squad.

Activation debits only on the server after atomic admission, stock, code, wallet,
and native checks. `SquadActivationDialog.vue` collects a required squad code.
Voluntary disable confirms that access stops immediately without refunding
unused prepaid time and requires fresh confirmation/prepayment on re-enable. Both
use durable operation receipts and stay fenced on live policy/offer/enrollment
identity.

`HourlyPage.test.ts` covers enrollment status, explicit enable/disable actions,
the acquired and released moments, renewal copy and the billing note,
funding-suspension notices, activation-code and voluntary-disable consent
invalidation on offer/enrollment replacement, legacy blocking, and failed
terminal receipts. `useHourly.test.ts` verifies disposal prevents late replies
from restarting receipt tracking or refreshes. Copy lives in
`../../../locales/*/hourly.json`; API types and requests live in `../../api/hourly.ts`.
The standalone browser-admin editor lives in `../admin/hourly` with no Telegram controls.

## Audit fixture

Open `/fixtures/hourly-audit.html` with the dev server; combine flags such as
`admin`, `light`, `zh`, `slow=2000`, `error`, `empty`, `paused`, `active`,
`suspended`, `activation`, `incompatible`, `conflict`, `queue`, `failed`,
`first`, `catalog`, `legacy`, `offer-hours`, `capacity`, `capacity-preparing`,
and `reduced-motion`.
