-- +goose Up
-- Optional per-node dedicated IPv6 ULA toggle; squad dedicatedIp stays display-only.
ALTER TABLE xnode_nodes ADD COLUMN dedicated_ipv6 BIGINT NOT NULL DEFAULT 0 CHECK(dedicated_ipv6 IN (0,1));
DROP TRIGGER compile_xnode_nodes_update ON xnode_nodes;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION compile_xnode_nodes_update_fn() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.config_id IS DISTINCT FROM NEW.config_id OR OLD.settings_cipher IS DISTINCT FROM NEW.settings_cipher OR OLD.enabled IS DISTINCT FROM NEW.enabled OR OLD.removing_at IS DISTINCT FROM NEW.removing_at OR OLD.mode IS DISTINCT FROM NEW.mode OR OLD.entry_node_id IS DISTINCT FROM NEW.entry_node_id OR OLD.dedicated_ipv6 IS DISTINCT FROM NEW.dedicated_ipv6 OR OLD.retired_at IS DISTINCT FROM NEW.retired_at THEN
  UPDATE xnode_compile_revision SET revision=revision+1 WHERE singleton=1;
 END IF;
 RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER compile_xnode_nodes_update AFTER UPDATE OF config_id,settings_cipher,enabled,removing_at,mode,entry_node_id,dedicated_ipv6,retired_at ON xnode_nodes FOR EACH ROW EXECUTE FUNCTION compile_xnode_nodes_update_fn();
-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
