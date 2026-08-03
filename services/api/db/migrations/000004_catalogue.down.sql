DROP INDEX IF EXISTS movies_popularity_idx;

ALTER TABLE movies
    DROP COLUMN IF EXISTS popularity,
    DROP COLUMN IF EXISTS vote_average,
    DROP COLUMN IF EXISTS vote_count,
    DROP COLUMN IF EXISTS original_language;

DROP TABLE IF EXISTS provider_sync_runs;
DROP TABLE IF EXISTS provider_sync_cursors;
DROP TABLE IF EXISTS movie_source_regions;
DROP TABLE IF EXISTS movie_sources;
DROP TABLE IF EXISTS movie_images;
DROP TABLE IF EXISTS movie_crew;
DROP TABLE IF EXISTS movie_cast;
DROP TABLE IF EXISTS people;
DROP TABLE IF EXISTS movie_genres;
DROP TABLE IF EXISTS genres;

UPDATE schema_migrations_meta
SET schema_version = '000003',
    applied_at = NOW()
WHERE id = 1;
