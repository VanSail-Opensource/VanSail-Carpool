# Spend optimization

Help members choose the most economical billing mode, reduce avoidable metered traffic and verify recorded spend from live ledger evidence.

Always inspect `GET /usage/breakdown`, `GET /ledger?size=25`, `GET /payg`, `GET /hourly` and `GET /balance` before giving cost advice.

## Comparing billing modes accurately

- **Traffic-priced (PAYG):** charges per measured gigabyte block (with a 100 MiB rolling 72-hour threshold and 72-hour validity on unused prepaid remainder). Best for light, bursty or intermittent browsing where idle hours should cost nothing.
- **Hourly:** charges for paid hours continuously (even while idle) with a minimum prepayment on enable and **no refund of unused prepaid time** if disabled early. Best for sustained, high-throughput sessions where measured per-GB traffic would cost more than the hourly rate.
- **Fixed-term (legacy history):** new fixed-term sales are closed; treat any existing term as active/historical context only.

## Practical ways to reduce spend

1. **Identify top drivers from `GET /usage/breakdown`:** distinguish physical PAYG/Combo node traffic from named Hourly squad hours, and always keep recorded actual costs separate from legacy estimates or unallocated items.
2. **Switch off idle Hourly squads early (with warning):** if a member is done with a heavy session and will not use the Hourly squad again soon, explain the no-refund rule on remaining prepaid time and ask whether they want to stop future hourly renewals.
3. **Toggle off unused PAYG squads:** use `PATCH /preferences` (after approval) to disable expensive squads the member does not intend to connect to accidentally.
4. **Route heavy non-proxy traffic away from costly nodes:** use `GET /routing` and `GET /routing/templates` to inspect whether large downloads or domestic traffic are transiting an expensive relay unnecessarily.

## Questions to ask

- Is your priority minimizing idle cost, lowering cost during heavy streaming/download sessions, or capping accidental spend?
- Which squads or regions do you actually use day to day?
- Are you seeing dynamic pricing shifts on a specific PAYG squad that you want to compare against Hourly offers?
