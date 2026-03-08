-- 002_api_keys.sql
-- API keys table

CREATE TABLE IF NOT EXISTS api_keys (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label             TEXT NOT NULL,
    provider          TEXT NOT NULL,                -- openai | anthropic | gemini | generic
    api_key_encrypted TEXT NOT NULL,               -- AES-256-GCM encrypted, base64-encoded
    status            TEXT NOT NULL DEFAULT 'active', -- active | paused | revoked
    rpm_limit         BIGINT NOT NULL DEFAULT 60,
    rph_limit         BIGINT NOT NULL DEFAULT 1000,
    daily_cost_limit  NUMERIC(12,6) NOT NULL DEFAULT 10,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_api_keys_user_id ON api_keys (user_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_status  ON api_keys (status);
