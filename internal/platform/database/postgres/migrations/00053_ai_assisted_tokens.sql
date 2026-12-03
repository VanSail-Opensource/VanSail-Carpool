-- +goose Up
CREATE TABLE ai_assisted_tokens (
    id TEXT COLLATE "C" PRIMARY KEY,
    user_id TEXT COLLATE "C" NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_generation BIGINT NOT NULL CHECK (account_generation >= 0),
    name TEXT COLLATE "C" NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at TIMESTAMPTZ NOT NULL,
    renewed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (renewed_at IS NULL OR renewed_at >= created_at),
    CHECK (expires_at = COALESCE(renewed_at, created_at) + INTERVAL '24 hours')
);
CREATE INDEX ai_assisted_tokens_owner ON ai_assisted_tokens(user_id, created_at DESC);
CREATE INDEX ai_assisted_tokens_expiry ON ai_assisted_tokens(expires_at);

-- Invalidate delegations inside the same transaction as an account retirement or block.
-- +goose StatementBegin
CREATE FUNCTION delete_ai_assisted_tokens_for_account() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM ai_assisted_tokens WHERE user_id = NEW.id;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER ai_assisted_tokens_account_change
AFTER UPDATE OF account_generation, account_status, bot_blocked, onboarding_state ON users
FOR EACH ROW WHEN (NEW.account_generation <> OLD.account_generation OR
    NEW.account_status <> 'active' OR NEW.bot_blocked <> 0 OR NEW.onboarding_state <> 'complete')
EXECUTE FUNCTION delete_ai_assisted_tokens_for_account();

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
