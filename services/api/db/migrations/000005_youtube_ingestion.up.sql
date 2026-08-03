-- Phase 4: admin roles, approved YouTube channels, source review support.

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'USER';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN ('USER', 'ADMIN'));

CREATE TABLE youtube_channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    youtube_channel_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    uploads_playlist_id TEXT,
    is_approved BOOLEAN NOT NULL DEFAULT TRUE,
    last_ingested_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX youtube_channels_approved_idx
    ON youtube_channels (is_approved)
    WHERE is_approved = TRUE;

CREATE TABLE source_review_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id UUID NOT NULL REFERENCES movie_sources (id) ON DELETE CASCADE,
    actor_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    from_status TEXT,
    to_status TEXT NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX source_review_events_source_id_idx ON source_review_events (source_id);

ALTER TABLE movie_sources
    ADD COLUMN IF NOT EXISTS source_title TEXT;

ALTER TABLE movie_sources
    ADD COLUMN IF NOT EXISTS channel_id TEXT;
