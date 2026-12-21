-- +goose Up
-- Remove retired xnode_nodes.multiplier_fp triggers and column; historical
-- xnode_node_rates and xnode_stream_rates evidence remains intact.
DROP TRIGGER IF EXISTS compile_xnode_node_catalog_metadata ON xnode_nodes;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION compile_xnode_node_catalog_metadata_fn() RETURNS trigger LANGUAGE plpgsql AS $vansail$
BEGIN
IF OLD.name IS DISTINCT FROM NEW.name OR OLD.country_code IS DISTINCT FROM NEW.country_code OR OLD.provider_name IS DISTINCT FROM NEW.provider_name THEN
 UPDATE xnode_compile_revision SET revision=revision+1 WHERE singleton=1;
END IF;
RETURN NEW;
END;
$vansail$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS xnode_multiplier_retired ON xnode_nodes;
DROP FUNCTION IF EXISTS xnode_multiplier_retired_fn();
ALTER TABLE xnode_nodes DROP COLUMN IF EXISTS multiplier_fp;
CREATE TRIGGER compile_xnode_node_catalog_metadata AFTER UPDATE OF name,country_code,provider_name ON xnode_nodes FOR EACH ROW EXECUTE FUNCTION compile_xnode_node_catalog_metadata_fn();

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
