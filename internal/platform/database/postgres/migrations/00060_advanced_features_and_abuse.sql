-- +goose Up
CREATE TABLE user_advanced_features (
  user_id TEXT COLLATE "C" PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  enabled BOOLEAN NOT NULL DEFAULT FALSE,
  enabled_at TIMESTAMPTZ,
  disabled_at TIMESTAMPTZ,
  cooldown_until TIMESTAMPTZ,
  warning_ack_version INTEGER NOT NULL DEFAULT 0,
  fingerprint_profile TEXT COLLATE "C" NOT NULL DEFAULT 'off'
    CHECK (fingerprint_profile IN ('off','win11','macos','android_cellular')),
  eim_nat_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  revision BIGINT NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE user_abuse_tier_logs (
  id BIGSERIAL PRIMARY KEY,
  user_id TEXT COLLATE "C" NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  node_id TEXT COLLATE "C" NOT NULL,
  node_name TEXT NOT NULL,
  direction TEXT COLLATE "C" NOT NULL CHECK (direction IN ('escalate','deescalate')),
  from_tier SMALLINT NOT NULL CHECK (from_tier BETWEEN 0 AND 4),
  to_tier SMALLINT NOT NULL CHECK (to_tier BETWEEN 0 AND 4),
  score_bps INTEGER NOT NULL CHECK (score_bps BETWEEN 0 AND 10000),
  action_summary TEXT NOT NULL DEFAULT '',
  occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_abuse_tier_logs_user_recent
  ON user_abuse_tier_logs (user_id, occurred_at DESC, id DESC);

CREATE TABLE xnode_abuse_events (
  id BIGSERIAL PRIMARY KEY,
  node_id TEXT COLLATE "C" NOT NULL,
  node_name TEXT NOT NULL DEFAULT '',
  user_id TEXT COLLATE "C",
  event_type TEXT COLLATE "C" NOT NULL,
  detail_json JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_xnode_abuse_events_created_brin
  ON xnode_abuse_events USING BRIN (created_at);

CREATE TABLE xnode_traffic_batch_dedupe (
  node_id TEXT COLLATE "C" NOT NULL,
  batch_id TEXT COLLATE "C" NOT NULL,
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (node_id, batch_id)
);

CREATE INDEX idx_xnode_traffic_batch_dedupe_received_brin
  ON xnode_traffic_batch_dedupe USING BRIN (received_at);

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'Authoritative schema downgrade is not supported'; END $$;
-- +goose StatementEnd
