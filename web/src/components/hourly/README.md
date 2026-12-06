# Hourly member access

`HourlyPage.vue` is the Charge by hour catalog entry. It omits a redundant
page heading and routine refresh toolbar; background polling and
confirmed-action refreshes keep the view current, while an error still offers a
contextual retry.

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
notices and squad cards. The block renders an animated lock/portal (`min-height: 12rem`)
with concise copy (`hourly.legacyTitle` and `hourly.legacyBlocked`); reduced motion
keeps gradients and rings static. Cards and activation/disable mutations are blocked
while `legacyBlocked` is set.

## Cards, stock, funding and regression coverage

`HourlySquadCard.vue` reuses the catalog `SquadPricingCard` presentation, adding
a localized enrollment status badge, paid-through time, the hourly renewal rate
(including idle hours), upfront minimum enable cost/hours, activation
eligibility, and capacity continuity. `HourlyPage.vue` shows the owner's wallet
balance and active squad count above the cards, plus one billing note stating
that paid hours include unmetered traffic and that enabled squads renew even
when idle. Enable/disable is a compact 44px toggle sitting beside the fact line;
blocked items explain their reason without emitting mutations.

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

`HourlyPage.test.ts` covers the wallet/active summary, status badge and renewal
copy, funding-suspension notices, activation-code and voluntary-disable consent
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
