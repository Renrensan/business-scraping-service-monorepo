-- API keys (Docker Hub style personal access tokens) for tools such as the WhatsApp chat bot.
-- The key itself is shown once when created and never stored: only its SHA-256 hash is kept.
-- A key acts as the admin who created it, can never delete anything, and stops working when it
-- is revoked, expires, or its admin is deactivated.
CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID NOT NULL REFERENCES admin_users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    prefix TEXT NOT NULL,             -- first characters of the key, to recognise it in the list
    key_hash TEXT NOT NULL UNIQUE,    -- hex SHA-256 of the full key
    access TEXT NOT NULL DEFAULT 'read_write' CHECK (access IN ('read', 'read_write')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,           -- NULL = never expires
    last_used_at TIMESTAMPTZ,
    last_used_ip TEXT NOT NULL DEFAULT '',
    revoked_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_api_keys_admin ON api_keys(admin_id, created_at DESC);
