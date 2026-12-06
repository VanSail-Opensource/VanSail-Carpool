# Interpret usage and costs

Separate recorded charges, fixed-term estimates and missing coverage when explaining recent consumption.

When a returning member opens a session, proactively summarize recent usage and costs as described in the `new-and-returning-members` guide: check the account first, then report the latest 72 hours and ask what they want to review.

Read `GET /usage/breakdown` for the rolling 72-hour window. Use the returned `from` and `to` values. The `coverage` object records the start of available observations, completeness, gaps and truncation. A gap or a short collection period can leave usage unknown.

`nodes` contains fixed-term and PAYG node attributions. `hourlySquads` groups hourly-enrollment records by squad. Use the server's omitted totals when it truncates the ranked entries. Counting an hourly squad again as node usage overstates the total.

The `cost` object distinguishes `actualMinor`, the `legacy` estimated share, `knownTotalMinor` and `unallocatedMinor`. Present actual and estimated amounts separately. Use the immutable ledger when answering whether the member was debited. Preserve byte counts and minor units as decimal integers during arithmetic.

For “what used my balance yesterday?”, give the time zone and report interval, check the ledger, then correlate the returned squad or node evidence. A 72-hour aggregate alone cannot establish yesterday's exact amount. Reservations and synchronization delays can affect the latest view. For hourly paid time and squad attribution, use `GET /hourly` and the `hourlySquads` entries.
