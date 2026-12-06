# Retired hourly byte-credit delivery

The pay-by-hour traffic limit system (daily full-speed allowances, combined
reduced-speed throttling, automatic decimal-GB extra-traffic purchases, the
in-memory `internal/hourly` allocator, durable `hourly_credit_*` byte-credit
grant/seal/proof delivery, and the 8,192-owner capacity limit) has been retired.

Pay-by-hour enrollments now compile as ordinary native proxy users governed
solely by their time-bound `PaidThrough` / `ValidUntil` billing periods with
unmetered traffic during paid hours.

Schema migration `00054_retire_hourly_traffic_limits.sql` archives any
pre-upgrade `hourly_extra_purchases` rows into `audit_events`
(`action = 'hourly.retired_extra_purchase'`), bumps `xnode_compile_revision`
where preparing or active hourly enrollments exist, and drops the retired
`hourly_extra_purchases`, `hourly_account_preferences`, `hourly_credit_days`,
`hourly_credit_reservations`, and `hourly_credit_agent_sequences` tables.
Immutable historical `ledger_entries` (`kind = 'hourly_extra_gb'`) remain
intact and continue to feed legacy `unallocatedMinor` totals in 72-hour Usage
Breakdown alongside archived `audit_events` metadata.
