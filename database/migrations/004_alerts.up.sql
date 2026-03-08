-- 004_alerts.sql
-- Alerts table

CREATE TYPE alert_type AS ENUM (
    'anomaly_detected',
    'cost_spike',
    'rate_limit_exceeded',
    'ip_blocked',
    'key_paused'
);

CREATE TABLE IF NOT EXISTS alerts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    api_key_id  UUID REFERENCES api_keys(id) ON DELETE SET NULL,
    alert_type  alert_type NOT NULL,
    message     TEXT NOT NULL,
    resolved    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_alerts_user_id    ON alerts (user_id);
CREATE INDEX IF NOT EXISTS idx_alerts_created_at ON alerts (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_resolved   ON alerts (resolved);
