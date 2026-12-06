-- +goose Up
-- Retire pay-by-hour traffic limits, daily pools, extra-traffic preferences, and
-- node byte-credit obligations while preserving immutable financial receipts.
INSERT INTO audit_events(id,actor_user_id,action,target_type,target_id,detail,created_at)
SELECT 'retired-hourly-extra:'||p.id,NULL,'hourly.retired_extra_purchase','user',p.owner_id,
 json_build_object(
  'purchaseId',p.id,
  'ownerId',p.owner_id,
  'accountGeneration',p.account_generation,
  'dayUtc',to_char(p.day_utc,'YYYY-MM-DD'),
  'blockIndex',p.block_index,
  'byteCount',p.byte_count,
  'unitPriceMinor',p.unit_price_minor,
  'policyVersion',p.policy_version,
  'ledgerId',p.ledger_id
 )::text,
 to_char(p.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
FROM hourly_extra_purchases p ON CONFLICT(id) DO NOTHING;

-- Record one summary only when installs actually held retired traffic-limit
-- state. Fresh installs keep no synthetic audit evidence, matching the other
-- forward retirements.
INSERT INTO audit_events(id,actor_user_id,action,target_type,target_id,detail,created_at)
SELECT 'hourly-traffic-limits-retirement',NULL,'hourly.traffic_limits_retired','system','hourly-traffic-limits',
 json_build_object(
  'extraPurchasesArchived',(SELECT COUNT(*) FROM hourly_extra_purchases),
  'creditDaysRetired',(SELECT COUNT(*) FROM hourly_credit_days),
  'creditReservationsRetired',(SELECT COUNT(*) FROM hourly_credit_reservations),
  'preferencesRetired',(SELECT COUNT(*) FROM hourly_account_preferences)
 )::text,
 vansail_now()
WHERE EXISTS(SELECT 1 FROM hourly_extra_purchases)
 OR EXISTS(SELECT 1 FROM hourly_credit_days)
 OR EXISTS(SELECT 1 FROM hourly_credit_reservations)
 OR EXISTS(SELECT 1 FROM hourly_account_preferences)
 OR EXISTS(SELECT 1 FROM hourly_enrollments WHERE status IN('preparing','active'))
ON CONFLICT(id) DO NOTHING;

UPDATE xnode_compile_revision SET revision=revision+1 WHERE singleton=1
 AND EXISTS(SELECT 1 FROM hourly_enrollments WHERE status IN('preparing','active'));

DROP TABLE hourly_extra_purchases;
DROP TABLE hourly_account_preferences;
DROP TABLE hourly_credit_reservations;
DROP TABLE hourly_credit_days;
DROP TABLE hourly_credit_agent_sequences;

DROP FUNCTION hourly_credit_reservation_guard_fn();
DROP FUNCTION hourly_credit_day_guard_fn();
DROP FUNCTION hourly_credit_sequence_guard_fn();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
