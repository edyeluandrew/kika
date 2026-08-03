-- Phase 1 foundation schema for Kika.
-- Later phases will extend these tables; never edit an applied migration.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE schema_migrations_meta (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    app_name TEXT NOT NULL DEFAULT 'kika',
    schema_version TEXT NOT NULL DEFAULT '000001',
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO schema_migrations_meta (id, app_name, schema_version)
VALUES (1, 'kika', '000001')
ON CONFLICT (id) DO NOTHING;

-- Users foundation (expanded in Phase 2)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX users_email_unique_active
    ON users (LOWER(email))
    WHERE deleted_at IS NULL;

CREATE TABLE profiles (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    bio TEXT,
    avatar_url TEXT,
    country_code CHAR(2),
    preferred_language TEXT NOT NULL DEFAULT 'en',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Content providers foundation (expanded in Phases 3–4)
CREATE TABLE content_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    provider_type TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO content_providers (code, name, provider_type)
VALUES
    ('tmdb', 'TMDB', 'METADATA'),
    ('watchmode', 'Watchmode', 'AVAILABILITY'),
    ('youtube', 'YouTube', 'PLAYBACK'),
    ('vimeo', 'Vimeo', 'PLAYBACK'),
    ('partner', 'Licensed Partner', 'PLAYBACK')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE movies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    original_title TEXT,
    overview TEXT,
    release_year INTEGER,
    runtime_seconds INTEGER,
    tmdb_id BIGINT UNIQUE,
    imdb_id TEXT UNIQUE,
    poster_url TEXT,
    backdrop_url TEXT,
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX movies_title_idx ON movies (title);
CREATE INDEX movies_published_idx ON movies (is_published)
    WHERE deleted_at IS NULL;
