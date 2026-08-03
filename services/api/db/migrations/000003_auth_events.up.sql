-- Persist authentication activity for auditing and support.

CREATE TABLE auth_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    email TEXT,
    ip_address TEXT,
    user_agent TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_events_type_check CHECK (
        event_type IN (
            'REGISTER',
            'LOGIN',
            'LOGOUT',
            'REFRESH',
            'LOGIN_FAILED',
            'REFRESH_FAILED'
        )
    )
);

CREATE INDEX auth_events_user_id_idx ON auth_events (user_id);
CREATE INDEX auth_events_created_at_idx ON auth_events (created_at DESC);
CREATE INDEX auth_events_type_idx ON auth_events (event_type);

UPDATE schema_migrations_meta
SET schema_version = '000003',
    applied_at = NOW()
WHERE id = 1;
