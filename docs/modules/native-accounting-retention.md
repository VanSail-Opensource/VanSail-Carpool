# Native accounting aggregation and retention

`database.XNodeFleetUsage` streams indexed date ranges in node/date order and
combines native reset-period rows with reconciled legacy rows using checked
integer addition. Browser-facing counters remain decimal strings in their
existing projections. Overflow fails explicitly rather than rounding totals.

Migration 087 adds query/expiry indexes without copying accounting data.
`retention_native.go` runs inside the existing backup-gated maintenance transaction:
each pass removes at most 1,000 expired service bindings and 1,000 superseded
multiplier boundaries below acknowledged report cursors. The current boundary,
future boundaries, report cursors, period participation and exact usage remain.

Purchase compaction excludes every native period reference and any unsettled
purchase lifecycle. This preserves refund evidence, unfinished journals and settled native
purchase identity while allowing existing legacy financial rollups to continue.
No live observations or duplicate upstream dataset are persisted. Hosted cases
in `retention_native_test.go` cover accounting preservation and precise aggregation.

## PAYG balance reconciliation

A committed balance change wakes the affected nodes and checks current funding
and telemetry. A debit above the unit price can retain the existing revision
when authorization, lease deadlines and connection controls match. Crossing the
funding threshold publishes the new access. Explicit baseline requests still
advance the revision.

## Renewal delivery

Before sending a node revision, the master records the participants for all its
hourly and combo periods in one transaction. An unavailable participant keeps
the operation pending while other nodes can receive their renewed access.
PAYG inventory supplies membership only. The master reads wallet eligibility
and prepaid expiry again when it issues a lease.
The master assigns each node a stable second in the 20-second renewal interval.
Healthy funded nodes receive 40 to 60 seconds of access on their own clock.
An earlier prepaid expiry still caps the lease when the wallet cannot buy another block.
