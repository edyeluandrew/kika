-- Phase 5: watch rooms (lobby create/join; sync comes in Phase 6).

CREATE TABLE watch_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL,
    movie_id UUID NOT NULL REFERENCES movies (id),
    host_user_id UUID NOT NULL REFERENCES users (id),
    source_id UUID REFERENCES movie_sources (id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'OPEN',
    max_members INTEGER NOT NULL DEFAULT 20,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,
    CONSTRAINT watch_rooms_status_check CHECK (status IN ('OPEN', 'CLOSED')),
    CONSTRAINT watch_rooms_max_members_check CHECK (max_members >= 2 AND max_members <= 50),
    CONSTRAINT watch_rooms_code_format_check CHECK (code ~ '^[A-Z0-9]{6}$')
);

CREATE UNIQUE INDEX watch_rooms_open_code_uidx
    ON watch_rooms (code)
    WHERE status = 'OPEN';

CREATE INDEX watch_rooms_movie_id_idx ON watch_rooms (movie_id);
CREATE INDEX watch_rooms_host_user_id_idx ON watch_rooms (host_user_id);
CREATE INDEX watch_rooms_status_created_idx ON watch_rooms (status, created_at DESC);

CREATE TABLE watch_room_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES watch_rooms (id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role TEXT NOT NULL DEFAULT 'MEMBER',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at TIMESTAMPTZ,
    CONSTRAINT watch_room_members_role_check CHECK (role IN ('HOST', 'MEMBER'))
);

CREATE UNIQUE INDEX watch_room_members_active_uidx
    ON watch_room_members (room_id, user_id)
    WHERE left_at IS NULL;

CREATE INDEX watch_room_members_user_id_idx ON watch_room_members (user_id);

UPDATE schema_migrations_meta
SET schema_version = '000006',
    applied_at = NOW()
WHERE id = 1;
