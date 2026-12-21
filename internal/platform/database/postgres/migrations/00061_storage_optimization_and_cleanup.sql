-- +goose Up
-- Remove retired xnode_nodes.multiplier_fp trigger and column; historical
-- xnode_node_rates and xnode_stream_rates evidence remains intact.
DROP TRIGGER IF EXISTS xnode_multiplier_retired ON xnode_nodes;
DROP FUNCTION IF EXISTS xnode_multiplier_retired_fn();
ALTER TABLE xnode_nodes DROP COLUMN IF EXISTS multiplier_fp;

-- Enable LZ4 TOAST compression on large text/JSON columns (PostgreSQL 14+).
-- +goose StatementBegin
DO $$
BEGIN
  IF current_setting('server_version_num')::int >= 140000 THEN
    EXECUTE 'ALTER TABLE ip_lookup_reports ALTER COLUMN report_json SET COMPRESSION lz4';
    EXECUTE 'ALTER TABLE ip_lookup_reports ALTER COLUMN live_state_json SET COMPRESSION lz4';
    EXECUTE 'ALTER TABLE ip_lookup_live_snapshots ALTER COLUMN details_json SET COMPRESSION lz4';
    EXECUTE 'ALTER TABLE statistics_snapshots ALTER COLUMN payload_json SET COMPRESSION lz4';
    EXECUTE 'ALTER TABLE xnode_configs ALTER COLUMN document_cipher SET COMPRESSION lz4';
    EXECUTE 'ALTER TABLE audit_events ALTER COLUMN detail SET COMPRESSION lz4';
  END IF;
END $$;
-- +goose StatementEnd

-- Tune fillfactor and autovacuum on high-churn tables.
ALTER TABLE xnode_usage_minutes SET (fillfactor = 85, autovacuum_vacuum_scale_factor = 0.05);
ALTER TABLE xnode_payg_minutes SET (fillfactor = 85, autovacuum_vacuum_scale_factor = 0.05);
ALTER TABLE xnode_payg_node_minutes SET (fillfactor = 85, autovacuum_vacuum_scale_factor = 0.05);
ALTER TABLE outbox_jobs SET (fillfactor = 80, autovacuum_vacuum_scale_factor = 0.05);
ALTER TABLE sessions SET (fillfactor = 80, autovacuum_vacuum_scale_factor = 0.05);

-- Compact BRIN indexes for append-only time-series cleanup scans.
CREATE INDEX IF NOT EXISTS idx_audit_events_created_brin
  ON audit_events USING BRIN (created_at);
CREATE INDEX IF NOT EXISTS idx_statistics_snapshots_generated_brin
  ON statistics_snapshots USING BRIN (generated_at);
CREATE INDEX IF NOT EXISTS idx_xnode_ddns_changes_observed_brin
  ON xnode_ddns_changes USING BRIN (observed_at);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
