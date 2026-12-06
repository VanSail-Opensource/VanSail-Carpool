# Hourly commerce persistence

This module owns wallet-backed activation, renewal and voluntary stops. It
performs SQL only. Vault operations, native preparation, native readiness,
presentation and the existing job executor belong to their services. Migration 43
introduces empty hourly relations; no legacy purchase converts.

`PrepareHourlyActivation` creates an unpaid `preparing` enrollment. The native
service then attaches its immutable principal and `NO_RESET` period.
`CommitHourlyActivation` rechecks the exact tuple, reviewed encrypted-policy
fingerprint, offer revision, existing squad activation code, stock, legacy
benefits and wallet funding before atomically debiting the full minimum enable
duration. One immutable receipt records rate, duration and paid-through;
replaying the same activation cannot debit the wallet again. Activation codes
are never stored by this module or included in fingerprints. Queued services must
keep them encrypted until the operation finishes.

Every financial path locks the user lifecycle before the wallet. Existing stock
locks and ordered enrollment rows run before committing receipts. Settings stay
encrypted: a validated policy snapshot supplied by the service is compared to the
locked stored ciphertext fingerprint. Services must not accept snapshots or
delivery evidence from member request bodies.

`SettleHourlyOwnerAvailable` consumes fresh server-native delivery guards and
charges due squads in immutable activation-time, then group-ID order. Missing,
expired or changed-revision evidence skips only that squad. PostgreSQL time after
lock waits determines the charged interval, rounded upward in integer minor
units; missed hours are never charged. Paid authorization ends at the receipt's
paid-through instant even when workers are delayed. The first renewal after a
minimum purchases only the remainder to the next UTC hour. A transaction crossing
its entire paid window or readiness TTL rolls back. Receipt replay never grants
a terminal activation again. The compile revision is checked once before own
mutations, since those same mutations advance the global native input revision.

`DisableHourlyEnrollment` retains the already-paid charge and allows immediate
repurchase even for enrollments with a legacy cooldown timestamp.
`CancelHourlyPreparation` additionally proves there is no paid receipt before
cancelling an unpaid intent. `DueHourlyOwnersPage` lets the existing scheduler
rotate past offline owners.

`notification_hourly.go` owns the member funding notices. Before an active
enrollment's paid-through boundary, the existing five-minute notification scan
queues one warning when the current hourly price exceeds the wallet. If the
settlement transaction then cannot fund the next hour, it inserts the definitive
`funding_suspended` notice inside the same wallet transaction that stops access.
Both event keys include the enrollment and paid-through boundary, so retries and
repeated scans dedupe; no member GET path writes notifications or charges.

The hourly policy worker checks each paid enrollment’s parent access flag
through the unique `xnode_identities.user_id` index on every poll. A missing or
disabled parent excludes its enrollment immediately. With a generic PostgreSQL
prepared plan this keeps the identity lookup proportional to paid enrollments.

Implementation entry points:

- `hourly_billing.go`, `hourly_billing_read.go` and
  `hourly_billing_delivery.go` define bounded inputs, reads and readiness checks.
- `hourly_billing_prepare.go`, `hourly_billing_activation.go` and
  `hourly_billing_cancel.go` manage the two-phase unpaid/paid transition.
- `hourly_billing_settlement.go`, `hourly_billing_receipts.go`,
  `hourly_billing_proration.go` and `hourly_billing_disable.go` own billing windows.
- `hourly_billing_legacy.go` and `hourly_billing_stock.go` preserve reciprocal
  legacy admission and shared capacity. New checkout/manual/automatic renewal
  inserts snapshot only `purchased_term_seconds`; historical NULLs remain NULL.

Hosted regressions are in `hourly_billing_fixture_test.go`,
`hourly_billing_activation_test.go`, `hourly_billing_admission_test.go`,
`hourly_billing_settlement_test.go`, `hourly_billing_disable_test.go`,
`hourly_billing_delivery_test.go`, `hourly_billing_paging_test.go`,
`hourly_billing_receipts_test.go`, `hourly_billing_legacy_test.go`,
`hourly_billing_wallet_test.go`, `hourly_billing_renewal_test.go` and
`hourly_billing_proration_test.go`.
