-- +goose Up
ALTER TABLE xnode_nodes ADD COLUMN mode TEXT COLLATE "C" NOT NULL DEFAULT 'normal' CHECK(mode IN ('normal','reverse_proxy'));
ALTER TABLE xnode_nodes ADD COLUMN entry_node_id TEXT COLLATE "C";
ALTER TABLE xnode_nodes ADD CONSTRAINT xnode_node_mode_entry CHECK ((mode='reverse_proxy' AND entry_node_id IS NOT NULL) OR (mode='normal' AND entry_node_id IS NULL));

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
