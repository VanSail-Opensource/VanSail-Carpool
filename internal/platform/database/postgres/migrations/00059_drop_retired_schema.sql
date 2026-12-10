-- +goose Up
-- Fail any lingering retired detector release jobs before removing abuse_* tables.
UPDATE outbox_jobs
SET status = 'failed', last_error = 'FEATURE_RETIRED', updated_at = vansail_now()
WHERE kind = 'proxy_restriction_release' AND status IN ('pending', 'processing');

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM abuse_temp_bans WHERE restored_at IS NULL) THEN
    RAISE EXCEPTION 'Cannot drop abuse_temp_bans while un-restored restrictions remain';
  END IF;
END $$;
-- +goose StatementEnd

-- Drop drained retired abuse/detector tables (children before parents).
DROP INDEX abuse_incident_facts_member;
DROP INDEX abuse_records_member;
DROP TABLE abuse_notification_deliveries;
DROP TABLE abuse_record_nodes;
DROP TABLE abuse_record_reasons;
DROP TABLE abuse_temp_bans;
DROP TABLE abuse_records;
DROP TABLE abuse_incident_facts;

-- Drop retired node compensation tables (children before parents).
DROP INDEX node_compensation_events_created_idx;
DROP INDEX node_compensation_events_status_cursor;
DROP INDEX node_compensation_one_observing_per_node;
DROP INDEX node_compensation_review_keys;
DROP TABLE node_compensation_event_recipients;
DROP TABLE node_compensation_event_squads;
DROP TABLE node_compensation_node_state;
DROP TABLE node_compensation_events;
DROP TABLE node_compensation_config;

-- Drop unused legacy upload, alias, and pre-Goose migration marker tables.
DROP INDEX backup_uploads_status_updated_idx;
DROP TABLE backup_uploads;
DROP TABLE xnode_period_aliases;
DROP TABLE schema_migrations;
DROP TABLE vansail_migration_state;

-- Drop unused indexes and retired columns from retained tables (metadata-only).
DROP INDEX backup_runs_upload_idempotency_idx;
DROP INDEX restore_jobs_request_key_idx;
ALTER TABLE users DROP COLUMN auto_traffic_reset_enabled;
ALTER TABLE backup_runs
  DROP COLUMN idempotency_key,
  DROP COLUMN request_fingerprint,
  DROP COLUMN sha256,
  DROP COLUMN original_filename;
ALTER TABLE pricing_renewal_quotes DROP COLUMN notice_at;
ALTER TABLE restore_jobs
  DROP COLUMN staged_path,
  DROP COLUMN rescue_path,
  DROP COLUMN source_sha256,
  DROP COLUMN request_actor_id,
  DROP COLUMN idempotency_key,
  DROP COLUMN request_fingerprint;

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
