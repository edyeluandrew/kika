-- Phase 3 catalogue: genres, people, sources, and sync cursors.

CREATE TABLE genres (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tmdb_id INTEGER UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE movie_genres (
    movie_id UUID NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    genre_id UUID NOT NULL REFERENCES genres (id) ON DELETE CASCADE,
    PRIMARY KEY (movie_id, genre_id)
);

CREATE TABLE people (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tmdb_id INTEGER UNIQUE,
    name TEXT NOT NULL,
    profile_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE movie_cast (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    character_name TEXT,
    cast_order INTEGER NOT NULL DEFAULT 0,
    UNIQUE (movie_id, person_id, character_name)
);

CREATE TABLE movie_crew (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    job TEXT NOT NULL,
    department TEXT,
    UNIQUE (movie_id, person_id, job)
);

CREATE TABLE movie_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    image_type TEXT NOT NULL,
    url TEXT NOT NULL,
    width INTEGER,
    height INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT movie_images_type_check CHECK (image_type IN ('POSTER', 'BACKDROP', 'STILL'))
);

CREATE TABLE movie_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id UUID NOT NULL REFERENCES movies (id) ON DELETE CASCADE,
    provider_id UUID NOT NULL REFERENCES content_providers (id),
    provider_content_id TEXT NOT NULL,
    playback_mode TEXT NOT NULL DEFAULT 'UNAVAILABLE',
    embed_url TEXT,
    external_url TEXT,
    embedding_allowed BOOLEAN NOT NULL DEFAULT FALSE,
    synchronization_supported BOOLEAN NOT NULL DEFAULT FALSE,
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    verification_status TEXT NOT NULL DEFAULT 'DISCOVERED',
    rights_valid_from TIMESTAMPTZ,
    rights_valid_until TIMESTAMPTZ,
    last_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT movie_sources_playback_mode_check CHECK (
        playback_mode IN ('IN_APP', 'EXTERNAL', 'BROWSER_EXTENSION', 'TRAILER_ONLY', 'UNAVAILABLE')
    ),
    CONSTRAINT movie_sources_verification_status_check CHECK (
        verification_status IN (
            'DISCOVERED',
            'METADATA_MATCHED',
            'SOURCE_VERIFIED',
            'PENDING_REVIEW',
            'PUBLISHED',
            'REJECTED',
            'DISABLED',
            'REMOVED'
        )
    ),
    UNIQUE (provider_id, provider_content_id)
);

CREATE INDEX movie_sources_movie_id_idx ON movie_sources (movie_id);
CREATE INDEX movie_sources_published_idx ON movie_sources (verification_status)
    WHERE deleted_at IS NULL AND verification_status = 'PUBLISHED';

CREATE TABLE movie_source_regions (
    source_id UUID NOT NULL REFERENCES movie_sources (id) ON DELETE CASCADE,
    country_code CHAR(2) NOT NULL,
    PRIMARY KEY (source_id, country_code)
);

CREATE TABLE provider_sync_cursors (
    provider_id UUID PRIMARY KEY REFERENCES content_providers (id) ON DELETE CASCADE,
    cursor_value TEXT NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ,
    last_status TEXT NOT NULL DEFAULT 'IDLE',
    last_error TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE provider_sync_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_id UUID NOT NULL REFERENCES content_providers (id) ON DELETE CASCADE,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'RUNNING',
    imported_count INTEGER NOT NULL DEFAULT 0,
    updated_count INTEGER NOT NULL DEFAULT 0,
    error_count INTEGER NOT NULL DEFAULT 0,
    message TEXT
);

ALTER TABLE movies
    ADD COLUMN IF NOT EXISTS popularity DOUBLE PRECISION NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS vote_average DOUBLE PRECISION NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS vote_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS original_language TEXT;

CREATE INDEX movies_popularity_idx ON movies (popularity DESC)
    WHERE deleted_at IS NULL AND is_published = TRUE;

UPDATE schema_migrations_meta
SET schema_version = '000004',
    applied_at = NOW()
WHERE id = 1;
