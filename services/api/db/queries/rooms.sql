-- name: CreateWatchRoom :one
INSERT INTO watch_rooms (code, movie_id, host_user_id, source_id, status, max_members)
VALUES ($1, $2, $3, $4, 'OPEN', $5)
RETURNING id, code, movie_id, host_user_id, source_id, status, max_members, created_at, closed_at;

-- name: GetWatchRoomByCode :one
SELECT
    id,
    code,
    movie_id,
    host_user_id,
    source_id,
    status,
    max_members,
    created_at,
    closed_at
FROM watch_rooms
WHERE UPPER(code) = UPPER(sqlc.arg(code))
LIMIT 1;

-- name: GetWatchRoomByID :one
SELECT
    id,
    code,
    movie_id,
    host_user_id,
    source_id,
    status,
    max_members,
    created_at,
    closed_at
FROM watch_rooms
WHERE id = $1
LIMIT 1;

-- name: CountActiveRoomMembers :one
SELECT COUNT(*)::bigint AS count
FROM watch_room_members
WHERE room_id = $1
  AND left_at IS NULL;

-- name: AddWatchRoomMember :one
INSERT INTO watch_room_members (room_id, user_id, role)
VALUES ($1, $2, $3)
RETURNING id, room_id, user_id, role, joined_at, left_at;

-- name: GetActiveRoomMember :one
SELECT id, room_id, user_id, role, joined_at, left_at
FROM watch_room_members
WHERE room_id = $1
  AND user_id = $2
  AND left_at IS NULL
LIMIT 1;

-- name: ListActiveRoomMembers :many
SELECT
    m.id,
    m.room_id,
    m.user_id,
    m.role,
    m.joined_at,
    m.left_at,
    u.display_name,
    u.email
FROM watch_room_members m
JOIN users u ON u.id = m.user_id
WHERE m.room_id = $1
  AND m.left_at IS NULL
ORDER BY
    CASE WHEN m.role = 'HOST' THEN 0 ELSE 1 END,
    m.joined_at ASC;

-- name: LeaveWatchRoom :one
UPDATE watch_room_members
SET left_at = NOW()
WHERE room_id = $1
  AND user_id = $2
  AND left_at IS NULL
RETURNING id, room_id, user_id, role, joined_at, left_at;

-- name: CloseWatchRoom :one
UPDATE watch_rooms
SET status = 'CLOSED',
    closed_at = NOW()
WHERE id = $1
  AND status = 'OPEN'
RETURNING id, code, movie_id, host_user_id, source_id, status, max_members, created_at, closed_at;

-- name: GetPublishedMovieForRoom :one
SELECT
    id,
    slug,
    title,
    overview,
    release_year,
    poster_url,
    backdrop_url
FROM movies
WHERE id = $1
  AND is_published = TRUE
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetPreferredRoomSource :one
SELECT
    s.id,
    s.movie_id,
    s.playback_mode,
    s.embed_url,
    s.external_url,
    s.verification_status,
    s.source_title,
    p.code AS provider_code,
    p.name AS provider_name
FROM movie_sources s
JOIN content_providers p ON p.id = s.provider_id
WHERE s.movie_id = $1
  AND s.deleted_at IS NULL
  AND s.verification_status = 'PUBLISHED'
  AND s.playback_mode = 'IN_APP'
  AND s.embed_url IS NOT NULL
ORDER BY s.updated_at DESC
LIMIT 1;
