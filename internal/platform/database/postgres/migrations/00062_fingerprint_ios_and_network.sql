-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  con_name text;
BEGIN
  FOR con_name IN
    SELECT c.conname
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    JOIN pg_namespace n ON n.oid = t.relnamespace
    WHERE n.nspname = current_schema()
      AND t.relname = 'user_advanced_features'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) LIKE '%fingerprint_profile%'
  LOOP
    EXECUTE format('ALTER TABLE user_advanced_features DROP CONSTRAINT %I', con_name);
  END LOOP;
END $$;
-- +goose StatementEnd

ALTER TABLE user_advanced_features
  ADD CONSTRAINT user_advanced_features_fingerprint_profile_check
  CHECK (fingerprint_profile IN (
    'off',
    'win11', 'win11_cellular',
    'macos', 'macos_cellular',
    'ios', 'ios_cellular',
    'android', 'android_cellular'
  ));

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
