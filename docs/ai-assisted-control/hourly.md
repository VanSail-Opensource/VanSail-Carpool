# Hourly access and traffic allowance

Check the real cost and readiness of an hourly squad, including minimum hours and extra full-speed traffic.

Read `GET /hourly`. Each `squads[]` entry pairs the offer with the member's eligibility and any existing enrollment. Read `offer.hourlyPrice`, `offer.requiredHours`, `requiredBalance`, `ready` and `reasonCode` before describing an activation. Minimum hours and prices can differ by offer.

An enabled enrollment renews by time, including idle time. The entry's `enrollment.paidThrough` identifies the paid boundary. In the Mini App the member can enable or disable hourly service after reviewing the confirmation. Disabling early stops access and unused prepaid time is not refunded.

The `usage` object separates the free daily allowance, used/reserved bytes, funded extra bytes and their expiry. The daily boundary is UTC. A reservation can cover usage that has yet to settle. When `accountingPending` is true, qualify the reading. Use `reducedRateBytesPerSecond` for the applicable reduced speed. For comparison, a link rate in bits per second is eight times the value in bytes per second.

Check `extraPreference` and the current policy before explaining an automatic extra purchase. The member controls it in the Mini App. Read the live price, block size and cutoff displayed there before they opt in.
