# PostgreSQL persistence

`retire_emby_upgrade_test.go` exercises the populated retirement migration, including historical charges and queued retries.

Schema 44 adds forward-only combo/hourly raw minute observations, explicit
history-start/coverage projections and enrollment compile-revision invalidation.
Actual clock boundaries use TIMESTAMPTZ. Historical legacy period generations
remain NULL when they were never recorded; existing purchases are not rewritten.
Node indexes support retirement tombstone decisions without scanning all history.
Financial debit, native quota counters and byte-credit obligations are separate
from these disposable presentation projections.

This package owns pgx connections, serializable write transactions, forward-only
Goose migrations, schema verification, single-master ownership and recovery
fingerprints. SQL callers author native PostgreSQL parameters and expressions;
the connector passes values and rows directly to pgx without dialect translation.

Schema 46 retires traffic multipliers at the next uncommitted legacy/stream
sequence after draining old writers. It refuses while the existing runtime-owner
lock is held, versions nodes and cursors, keeps committed rate/usage/financial facts
and fences future policy writes at 1x. Its READ COMMITTED transaction deliberately
reads final cursors after the table-lock wait. See
[the cutover contract](../multiplier_retirement.md) and hosted `multiplier_*_test.go`.
`multiplier_fixture_test.go` builds an isolated populated pre-retirement database;
`multiplier_evidence_test.go` compares complete original cursor/rate facts.
`multiplier_upgrade_test.go` verifies ownership refusal, exact historical records,
future policy guards and exhausted cursors. `multiplier_drain_test.go` verifies
writer drain and rejection of stale node/cursor transaction snapshots.

Schema 47 adds `hourly_offers.required_hours` (`0..2562047`), a per-squad funding
threshold where zero inherits the account-wide `activationHours`. Existing offers
stay valid at zero, and the column is additive metadata only: no purchase, wallet
entry or settlement receipt is converted.

- `open.go` configures UTC, pool bounds and statement/lock/connect deadlines.
  `Migrate` takes the existing advisory session lock; `VerifyVersion` refuses
  incomplete or future histories. Migrate as the schema owner, then start the
  restricted application role with startup migration disabled.
- `connector.go` defaults write transactions to serializable and delegates native
  preparation/querying/session reset. `metrics.go` records bounded transaction
  duration, failure and retry counters, without SQL or argument labels.
- `runtime.go` owns the independent scheduler lock and reconnecting LISTEN hints.
  Losing ownership stops the runtime. Notifications never replace durable polling.
- `schema.go`, `contract.go` and `contract.json` verify native column types,
  primary keys, C text collation, indexes and triggers through PostgreSQL catalogs.
  Canonical JSON, encrypted credentials and timestamps remain unchanged TEXT.
- `recovery.go` takes a repeatable-read snapshot and checks schema/encryption.
  `recovery_digest.go` streams exact values into deterministic table/sequence
  digests; `recovery_invariants.go` verifies ledger balances and associated-data
  encryption contexts. These functions never export plaintext records or mutate
  accounting. `db-schema fingerprint` exposes the bounded evidence document.
  Boolean values retain a distinct deterministic type in these fingerprints;
  `recovery_digest_bool_test.go` covers true/false and scalar type separation.
  Native DATE and TIMESTAMPTZ values retain their own type and canonical UTC
  precision. `recovery_digest_time_test.go` checks location/precision boundaries;
  `recovery_time_integration_test.go` fingerprints populated hourly rows through
  pgx, checks time-zone stability and detects a one-microsecond stored change.
- `recovery_sequences.go` adds exact next-value state and options for every
  sequence owned by the inspected application tables, plus the standalone native
  identity sequence. The legacy `sequences` report field remains available;
  `sequenceStates` also covers durable FIFO and pricing identities and preserves
  uncalled values. `recovery_sequences_test.go` detects sequence-only changes
  without changing table rows, including `is_called` and increment changes.
  Sequences are not MVCC snapshots: recovery verification still requires stopped
  writers as documented by the offline recovery procedure.
  The schema and table digest also include the outbox `claim_generation`, so a
  changed or missing durable attempt fence cannot pass recovery verification.
  `recovery_outbox_test.go` covers a fence-only change with all other rows and
  sequence states unchanged, plus a missing-column schema failure.

Schema 32 replaces the live JSON checks, time/string expression indexes and paid
access trigger functions, then drops obsolete compatibility functions without
CASCADE. Applied migrations 1 through 31 are immutable upgrade history. No data
import, identity relinking, source fingerprint activation or file replacement is
part of startup. Historical migration-state and audit rows remain preserved.
Native timestamp indexes have microsecond precision; cache selection compares
original timestamp text in Go to retain nanosecond ordering within equal buckets.

Hosted checks: `schema_test.go` covers fresh/repeated migration, JSON contracts,
native values, immutable financial constraints and future-version refusal.
`upgrade_test.go` replays populated upgrades through version 31, fingerprints all
authoritative records before/after version 32, checks removal of live compatibility
objects and verifies idempotence. `retirement_upgrade_test.go` and
`community_retirement_upgrade_test.go` seed and verify retained historical
accounting/reward evidence. `runtime_test.go` checks ownership and notifications.
No local automated suites are permitted by repository policy.

`recovery_connection_ip.go` verifies retained IP ciphertext against its canonical
scope or exact historical-owner evidence from `member_identity_aliases`. Alias
selection is bounded and included in the same query, so recovery works inside
one read-only transaction without nested active pgx queries. This compatibility
read changes neither ciphertext nor account/native identity authority.

Native scalar flag projections use PostgreSQL boolean-to-integer casts explicitly; Go integer consumers do not depend on connector row coercion. Fixture users use existing Telegram identity columns and never recreate retired username fields.

Schema 33 adds boot-scoped deduplication, rate boundaries and period-node seal
references. These are necessary durable accounting evidence; live reports,
source IPs and agent buffers remain volatile. Legacy cursors, rates and all old
columns/financial facts remain unchanged. Populated upgrade fingerprints compare
every original column through the identical pre-upgrade projection; added native
objects are checked separately through the complete schema contract.

Schema 34 adds only the disposable `xnode_payg_node_minutes` direction summaries.
Its native timestamp and exact numeric counters do not alter any historical
financial facts, credentials or applied migration. Node IDs deliberately have
no cascading node foreign key; user erasure can clear this ephemeral history.

Schema 36 retires member firewall features: paid grants receive release versions,
obsolete pending jobs/receipts receive explicit retirement codes, existing blocks
are queued for confirmed cleanup, and the unused combo whitelist quota is dropped.
No financial/audit evidence or terminal receipt is rewritten. Encrypted DIY
whitelists are removed by startup versioned resealing before HTTP admission.

Schema 37 adds only nullable owner first-sync evidence on xnode_identities.
No node-wide readiness or historical traffic is used as a backfill. Exact
configuration membership is supplied by authenticated applied-state processing;
the timestamp is written once and ordinary identity upserts preserve it.

`upgrade_audit_test.go` compares original audits separately from appended retirement evidence.

`recovery_payment.go` authenticates current payment-profile contexts first. The
two migrated built-in provider IDs may use their original settings context only
when the retained encrypted setting is byte-identical to the profile ciphertext.
Custom IDs, changed ciphertext, missing/plaintext settings and failed original
authentication are refused. Disabled profiles are checked too. Verification
returns no plaintext and never reseals credentials, changes a provider or edits
financial/operational evidence. `recovery_payment_test.go` covers exact scope,
key, envelope and historical-proof boundaries;
`recovery_payment_integration_test.go` exercises the complete read-only snapshot
against isolated hosted PostgreSQL and checks retained records remain unchanged.

Schema 49 conservatively clears historical member first-sync timestamps once.
New confirmation binds compiled owner generation, accounting period and both
principal/owner credential hashes, under serializable lifecycle/material locks.
Purge and material rotation clear prior proof; token-only changes preserve it.
Fresh authenticated membership restores readiness, including forced publication
when the native digest is unchanged. No financial or credential data is migrated.

`first_sync_upgrade_test.go` upgrades a populated schema48 snapshot through49,
checks member-proof invalidation and retained service proof, fingerprints all other
native/financial fields and sequences, and verifies repeated migration preserves
newly confirmed readiness.

## Pricing summary recovery state

Schema 50 preserves compacted analytics as sealed snapshots and marks later
material source changes stale. Unsealed complete-source summaries become dirty
until their next full rebuild. Legacy groups that might already have lost detail
are conservatively sealed/stale; recent metrics stay visible as dirty until
recomputed. All three flags are part of the native schema and recovery digest.
The migration changes only derived summary state and adds guards/triggers; source
facts, contracts, purchases and financial records remain untouched.

`pricing_summary_upgrade_test.go` rehearses the populated 49-to-50 transition,
compares every source/financial table fingerprint, verifies preserved old metrics
and explicit uncertainty, rejects sealed rewrites, and checks restart idempotency.
The database-level `pricing_calibration_*` / `pricing_validation_*` regressions cover shared writer gates,
late source updates, conflict-ignored inserts and retained metric evidence.

## Retiring hourly traffic limits

Schema 54 archives any settled `hourly_extra_purchases` receipts into
`audit_events` (`hourly.retired_extra_purchase`), records one retirement summary
audit event only when retired state existed, bumps `xnode_compile_revision` when
preparing or active hourly enrollments exist, and drops the operational
daily-pool, extra-traffic, preference, and byte-credit reservation tables without
rewriting immutable ledger rows or time-billing settlements.
`usageBreakdownUnallocatedTx` reads those archived `hourly_extra_purchases` audit
records joined with `ledger_entries`.

## Dropping retired compatibility schema

Schema 59 fails any remaining pending/processing `proxy_restriction_release`
outbox jobs with `FEATURE_RETIRED`, asserts no un-restored `abuse_temp_bans`
remain, and drops the 15 retired compatibility tables (`abuse_*`,
`node_compensation_*`, `backup_uploads`, `xnode_period_aliases`,
`schema_migrations`, and `vansail_migration_state`), 9 unused indexes, and 12
unused columns across `users`, `backup_runs`, `pricing_renewal_quotes`, and
`restore_jobs`.
