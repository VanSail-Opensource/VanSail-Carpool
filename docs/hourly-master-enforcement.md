# Hourly master control-plane lifecycle

The former `X-XNode-Hourly` / `wire.User.Hourly` daily quota and reduced-rate
enforcement path, in-memory coordinator (`Master.HourlyCapable`), and credit
grant/proof transport lanes have been retired.

Live pay-by-hour enrollments now compile through `hourly_compile.go` as
standard `wire.User` entries containing only `AccountingPeriod` and the paid
`ValidUntil` expiry boundary, matching unlimited-traffic hourly billing without
per-byte allowances or throttles.

To support clean upgrades and historical journal draining from mixed agent
versions, the master retains the read-only `X-XNode-Hourly-Accounting: v1`
response header whenever the repository supports atomic traffic history
(`HourlyTrafficHistoryReady`) and boot-scoped stream cursors. Accepted historical
`HourlySamples` continue to be recorded atomically with ordinary native traffic
receipts, while ordinary `TrafficSample`s for paid hourly periods attribute
usage directly into `xnode_usage_minutes` (`billing_mode = 'hourly'`) without
double counting.
