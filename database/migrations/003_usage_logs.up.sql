-- 003_usage_logs.sql
-- Usage logs table

CREATE TABLE IF NOT EXISTS usage_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key_id    UUID NOT NULL REFERENCES api_keys(id) ON DELETE CASCADE,
    endpoint      TEXT NOT NULL,
    request_count BIGINT NOT NULL DEFAULT 1,
    token_count   BIGINT NOT NULL DEFAULT 0,
    cost          NUMERIC(12,6) NOT NULL DEFAULT 0,
    ip_address    TEXT NOT NULL,
    timestamp     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_usage_logs_api_key_id  ON usage_logs (api_key_id);
CREATE INDEX IF NOT EXISTS idx_usage_logs_timestamp   ON usage_logs (timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_usage_logs_ip          ON usage_logs (ip_address);
