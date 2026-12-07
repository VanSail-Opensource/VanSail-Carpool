-- +goose Up
-- Record the manually marked dedicated-IP merchandising flag for a squad
-- product. It is administrator-authored display metadata, not upstream state:
-- X-Node remains authoritative for squad identity and access. Existing rows
-- keep the default "not dedicated".
ALTER TABLE squad_product_overrides ADD COLUMN dedicated_ip BIGINT NOT NULL DEFAULT 0
 CHECK(dedicated_ip IN (0,1));

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
