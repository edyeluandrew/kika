DROP TABLE IF EXISTS source_review_events;
DROP TABLE IF EXISTS youtube_channels;

ALTER TABLE movie_sources
    DROP COLUMN IF EXISTS channel_id;

ALTER TABLE movie_sources
    DROP COLUMN IF EXISTS source_title;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    DROP COLUMN IF EXISTS role;
