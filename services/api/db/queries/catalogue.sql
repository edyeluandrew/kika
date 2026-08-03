-- name: UpsertGenreByTMDBID :one
INSERT INTO genres (tmdb_id, slug, name)
VALUES ($1, $2, $3)
ON CONFLICT (tmdb_id) DO UPDATE
SET name = EXCLUDED.name,
    slug = EXCLUDED.slug
RETURNING id, tmdb_id, slug, name, created_at;

-- name: GetGenreBySlug :one
SELECT id, tmdb_id, slug, name, created_at
FROM genres
WHERE slug = $1
LIMIT 1;

-- name: ListGenres :many
SELECT id, tmdb_id, slug, name, created_at
FROM genres
ORDER BY name ASC;

-- name: UpsertMovieByTMDBID :one
INSERT INTO movies (
    slug,
    title,
    original_title,
    overview,
    release_year,
    runtime_seconds,
    tmdb_id,
    imdb_id,
    poster_url,
    backdrop_url,
    is_published,
    popularity,
    vote_average,
    vote_count,
    original_language,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW()
)
ON CONFLICT (tmdb_id) DO UPDATE
SET
    slug = EXCLUDED.slug,
    title = EXCLUDED.title,
    original_title = EXCLUDED.original_title,
    overview = EXCLUDED.overview,
    release_year = EXCLUDED.release_year,
    runtime_seconds = EXCLUDED.runtime_seconds,
    imdb_id = COALESCE(EXCLUDED.imdb_id, movies.imdb_id),
    poster_url = EXCLUDED.poster_url,
    backdrop_url = EXCLUDED.backdrop_url,
    is_published = EXCLUDED.is_published,
    popularity = EXCLUDED.popularity,
    vote_average = EXCLUDED.vote_average,
    vote_count = EXCLUDED.vote_count,
    original_language = EXCLUDED.original_language,
    updated_at = NOW(),
    deleted_at = NULL
RETURNING *;

-- name: ReplaceMovieGenres :exec
DELETE FROM movie_genres WHERE movie_id = $1;

-- name: InsertMovieGenre :exec
INSERT INTO movie_genres (movie_id, genre_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: GetProviderByCode :one
SELECT id, code, name, provider_type, is_active, created_at, updated_at
FROM content_providers
WHERE code = $1
LIMIT 1;

-- name: UpsertProviderSyncCursor :one
INSERT INTO provider_sync_cursors (provider_id, cursor_value, last_synced_at, last_status, last_error, updated_at)
VALUES ($1, $2, NOW(), $3, $4, NOW())
ON CONFLICT (provider_id) DO UPDATE
SET cursor_value = EXCLUDED.cursor_value,
    last_synced_at = EXCLUDED.last_synced_at,
    last_status = EXCLUDED.last_status,
    last_error = EXCLUDED.last_error,
    updated_at = NOW()
RETURNING *;

-- name: GetProviderSyncCursor :one
SELECT provider_id, cursor_value, last_synced_at, last_status, last_error, updated_at
FROM provider_sync_cursors
WHERE provider_id = $1
LIMIT 1;

-- name: CreateProviderSyncRun :one
INSERT INTO provider_sync_runs (provider_id, status)
VALUES ($1, 'RUNNING')
RETURNING *;

-- name: FinishProviderSyncRun :one
UPDATE provider_sync_runs
SET finished_at = NOW(),
    status = $2,
    imported_count = $3,
    updated_count = $4,
    error_count = $5,
    message = $6
WHERE id = $1
RETURNING *;

-- name: CountPublishedMovies :one
SELECT COUNT(*)::bigint
FROM movies m
WHERE m.deleted_at IS NULL
  AND m.is_published = TRUE
  AND (
    sqlc.narg(search)::text IS NULL
    OR m.title ILIKE '%' || sqlc.narg(search)::text || '%'
    OR m.overview ILIKE '%' || sqlc.narg(search)::text || '%'
  )
  AND (
    sqlc.narg(genre_slug)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_genres mg
      JOIN genres g ON g.id = mg.genre_id
      WHERE mg.movie_id = m.id
        AND g.slug = sqlc.narg(genre_slug)
    )
  )
  AND (
    sqlc.narg(playable)::bool IS NULL
    OR sqlc.narg(playable)::bool = FALSE
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND ms.playback_mode = 'IN_APP'
    )
  )
  AND (
    sqlc.narg(country)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      JOIN movie_source_regions msr ON msr.source_id = ms.id
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND msr.country_code = sqlc.narg(country)
    )
    OR NOT EXISTS (
      SELECT 1 FROM movie_sources ms2
      WHERE ms2.movie_id = m.id AND ms2.deleted_at IS NULL
    )
  )
  AND (
    sqlc.narg(provider_code)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      JOIN content_providers cp ON cp.id = ms.provider_id
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND cp.code = sqlc.narg(provider_code)
    )
  );

-- name: ListPublishedMovies :many
SELECT
    m.id,
    m.slug,
    m.title,
    m.original_title,
    m.overview,
    m.release_year,
    m.runtime_seconds,
    m.tmdb_id,
    m.imdb_id,
    m.poster_url,
    m.backdrop_url,
    m.is_published,
    m.popularity,
    m.vote_average,
    m.vote_count,
    m.original_language,
    m.created_at,
    m.updated_at,
    EXISTS (
      SELECT 1
      FROM movie_sources ms
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND ms.playback_mode = 'IN_APP'
    ) AS is_playable
FROM movies m
WHERE m.deleted_at IS NULL
  AND m.is_published = TRUE
  AND (
    sqlc.narg(search)::text IS NULL
    OR m.title ILIKE '%' || sqlc.narg(search)::text || '%'
    OR m.overview ILIKE '%' || sqlc.narg(search)::text || '%'
  )
  AND (
    sqlc.narg(genre_slug)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_genres mg
      JOIN genres g ON g.id = mg.genre_id
      WHERE mg.movie_id = m.id
        AND g.slug = sqlc.narg(genre_slug)
    )
  )
  AND (
    sqlc.narg(playable)::bool IS NULL
    OR sqlc.narg(playable)::bool = FALSE
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND ms.playback_mode = 'IN_APP'
    )
  )
  AND (
    sqlc.narg(country)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      JOIN movie_source_regions msr ON msr.source_id = ms.id
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND msr.country_code = sqlc.narg(country)
    )
    OR NOT EXISTS (
      SELECT 1 FROM movie_sources ms2
      WHERE ms2.movie_id = m.id AND ms2.deleted_at IS NULL
    )
  )
  AND (
    sqlc.narg(provider_code)::text IS NULL
    OR EXISTS (
      SELECT 1
      FROM movie_sources ms
      JOIN content_providers cp ON cp.id = ms.provider_id
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND cp.code = sqlc.narg(provider_code)
    )
  )
ORDER BY
  CASE WHEN sqlc.narg(sort)::text = 'trending' THEN m.popularity END DESC NULLS LAST,
  m.popularity DESC,
  m.title ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetMovieByID :one
SELECT
    m.id,
    m.slug,
    m.title,
    m.original_title,
    m.overview,
    m.release_year,
    m.runtime_seconds,
    m.tmdb_id,
    m.imdb_id,
    m.poster_url,
    m.backdrop_url,
    m.is_published,
    m.popularity,
    m.vote_average,
    m.vote_count,
    m.original_language,
    m.created_at,
    m.updated_at,
    EXISTS (
      SELECT 1
      FROM movie_sources ms
      WHERE ms.movie_id = m.id
        AND ms.deleted_at IS NULL
        AND ms.verification_status = 'PUBLISHED'
        AND ms.playback_mode = 'IN_APP'
    ) AS is_playable
FROM movies m
WHERE m.id = $1
  AND m.deleted_at IS NULL
LIMIT 1;

-- name: ListMovieGenres :many
SELECT g.id, g.tmdb_id, g.slug, g.name, g.created_at
FROM genres g
JOIN movie_genres mg ON mg.genre_id = g.id
WHERE mg.movie_id = $1
ORDER BY g.name ASC;

-- name: ListMovieSources :many
SELECT
    ms.id,
    ms.movie_id,
    ms.provider_id,
    cp.code AS provider_code,
    cp.name AS provider_name,
    ms.provider_content_id,
    ms.playback_mode,
    ms.embed_url,
    ms.external_url,
    ms.embedding_allowed,
    ms.synchronization_supported,
    ms.verified,
    ms.verification_status,
    ms.source_title,
    ms.channel_id,
    ms.rights_valid_from,
    ms.rights_valid_until,
    ms.last_verified_at,
    ms.created_at,
    ms.updated_at
FROM movie_sources ms
JOIN content_providers cp ON cp.id = ms.provider_id
WHERE ms.movie_id = $1
  AND ms.deleted_at IS NULL
  AND (
    sqlc.narg(include_unpublished)::bool = TRUE
    OR ms.verification_status = 'PUBLISHED'
  )
ORDER BY
  CASE ms.verification_status WHEN 'PUBLISHED' THEN 0 ELSE 1 END,
  ms.created_at DESC;

-- name: CountMovies :one
SELECT COUNT(*)::bigint
FROM movies
WHERE deleted_at IS NULL;

-- name: ListMoviesNeedingAvailability :many
SELECT id, tmdb_id, title
FROM movies
WHERE deleted_at IS NULL
  AND is_published = TRUE
  AND tmdb_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1
    FROM movie_sources ms
    JOIN content_providers cp ON cp.id = ms.provider_id
    WHERE ms.movie_id = movies.id
      AND ms.deleted_at IS NULL
      AND cp.code = 'watchmode'
      AND ms.verification_status = 'PUBLISHED'
  )
ORDER BY popularity DESC
LIMIT sqlc.arg(page_limit);

-- name: ListMoviesNeedingTMDBProviders :many
SELECT id, tmdb_id, title
FROM movies
WHERE deleted_at IS NULL
  AND is_published = TRUE
  AND tmdb_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1
    FROM movie_sources ms
    JOIN content_providers cp ON cp.id = ms.provider_id
    WHERE ms.movie_id = movies.id
      AND ms.deleted_at IS NULL
      AND cp.code = 'tmdb'
      AND ms.playback_mode = 'EXTERNAL'
      AND ms.verification_status = 'PUBLISHED'
  )
ORDER BY popularity DESC
LIMIT sqlc.arg(page_limit);


-- name: FindMoviesByTitle :many
SELECT id, slug, title, original_title, release_year, poster_url
FROM movies
WHERE deleted_at IS NULL
  AND is_published = TRUE
  AND (
    title ILIKE '%' || sqlc.arg(query)::text || '%'
    OR COALESCE(original_title, '') ILIKE '%' || sqlc.arg(query)::text || '%'
  )
ORDER BY popularity DESC
LIMIT 10;

-- name: UpsertMovieSource :one
INSERT INTO movie_sources (
    movie_id,
    provider_id,
    provider_content_id,
    playback_mode,
    embed_url,
    external_url,
    embedding_allowed,
    synchronization_supported,
    verified,
    verification_status,
    source_title,
    channel_id,
    last_verified_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW()
)
ON CONFLICT (provider_id, provider_content_id) DO UPDATE
SET
    movie_id = EXCLUDED.movie_id,
    playback_mode = EXCLUDED.playback_mode,
    embed_url = EXCLUDED.embed_url,
    external_url = EXCLUDED.external_url,
    embedding_allowed = EXCLUDED.embedding_allowed,
    synchronization_supported = EXCLUDED.synchronization_supported,
    verified = EXCLUDED.verified,
    verification_status = CASE
        WHEN movie_sources.verification_status IN ('PUBLISHED', 'REJECTED', 'DISABLED', 'REMOVED')
            THEN movie_sources.verification_status
        ELSE EXCLUDED.verification_status
    END,
    source_title = EXCLUDED.source_title,
    channel_id = EXCLUDED.channel_id,
    last_verified_at = EXCLUDED.last_verified_at,
    updated_at = NOW(),
    deleted_at = NULL
RETURNING *;

-- name: GetMovieSourceByID :one
SELECT
    ms.id,
    ms.movie_id,
    ms.provider_id,
    cp.code AS provider_code,
    cp.name AS provider_name,
    ms.provider_content_id,
    ms.playback_mode,
    ms.embed_url,
    ms.external_url,
    ms.embedding_allowed,
    ms.synchronization_supported,
    ms.verified,
    ms.verification_status,
    ms.source_title,
    ms.channel_id,
    ms.rights_valid_from,
    ms.rights_valid_until,
    ms.last_verified_at,
    ms.created_at,
    ms.updated_at
FROM movie_sources ms
JOIN content_providers cp ON cp.id = ms.provider_id
WHERE ms.id = $1
  AND ms.deleted_at IS NULL
LIMIT 1;

-- name: ListPendingMovieSources :many
SELECT
    ms.id,
    ms.movie_id,
    m.title AS movie_title,
    m.poster_url AS movie_poster_url,
    ms.provider_id,
    cp.code AS provider_code,
    cp.name AS provider_name,
    ms.provider_content_id,
    ms.playback_mode,
    ms.embed_url,
    ms.external_url,
    ms.embedding_allowed,
    ms.synchronization_supported,
    ms.verified,
    ms.verification_status,
    ms.source_title,
    ms.channel_id,
    ms.created_at,
    ms.updated_at
FROM movie_sources ms
JOIN content_providers cp ON cp.id = ms.provider_id
JOIN movies m ON m.id = ms.movie_id
WHERE ms.deleted_at IS NULL
  AND ms.verification_status = 'PENDING_REVIEW'
ORDER BY ms.created_at ASC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountPendingMovieSources :one
SELECT COUNT(*)::bigint
FROM movie_sources
WHERE deleted_at IS NULL
  AND verification_status = 'PENDING_REVIEW';

-- name: UpdateMovieSourceReview :one
UPDATE movie_sources
SET verification_status = $2,
    playback_mode = $3,
    verified = $4,
    embedding_allowed = $5,
    synchronization_supported = $6,
    last_verified_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING *;

-- name: InsertSourceReviewEvent :one
INSERT INTO source_review_events (source_id, actor_user_id, from_status, to_status, note)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListYouTubeChannels :many
SELECT id, youtube_channel_id, title, uploads_playlist_id, is_approved, last_ingested_at, created_at, updated_at
FROM youtube_channels
ORDER BY title ASC;

-- name: GetYouTubeChannelByID :one
SELECT id, youtube_channel_id, title, uploads_playlist_id, is_approved, last_ingested_at, created_at, updated_at
FROM youtube_channels
WHERE id = $1
LIMIT 1;

-- name: UpsertYouTubeChannel :one
INSERT INTO youtube_channels (youtube_channel_id, title, uploads_playlist_id, is_approved, updated_at)
VALUES ($1, $2, $3, $4, NOW())
ON CONFLICT (youtube_channel_id) DO UPDATE
SET title = EXCLUDED.title,
    uploads_playlist_id = COALESCE(EXCLUDED.uploads_playlist_id, youtube_channels.uploads_playlist_id),
    is_approved = EXCLUDED.is_approved,
    updated_at = NOW()
RETURNING *;

-- name: MarkYouTubeChannelIngested :one
UPDATE youtube_channels
SET last_ingested_at = NOW(),
    uploads_playlist_id = COALESCE(sqlc.narg(uploads_playlist_id), uploads_playlist_id),
    updated_at = NOW()
WHERE id = $1
RETURNING *;
