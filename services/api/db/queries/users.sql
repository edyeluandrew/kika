-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, role)
VALUES ($1, $2, $3, $4)
RETURNING id, email, password_hash, display_name, role, is_active, created_at, updated_at, deleted_at;

-- name: CreateProfile :one
INSERT INTO profiles (user_id, country_code, preferred_language)
VALUES ($1, $2, $3)
RETURNING user_id, bio, avatar_url, country_code, preferred_language, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, display_name, role, is_active, created_at, updated_at, deleted_at
FROM users
WHERE LOWER(email) = LOWER(sqlc.arg(email))
  AND deleted_at IS NULL
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, password_hash, display_name, role, is_active, created_at, updated_at, deleted_at
FROM users
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;

-- name: UpdateUserRole :one
UPDATE users
SET role = $2,
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING id, email, password_hash, display_name, role, is_active, created_at, updated_at, deleted_at;

-- name: GetProfileByUserID :one
SELECT user_id, bio, avatar_url, country_code, preferred_language, created_at, updated_at
FROM profiles
WHERE user_id = $1
LIMIT 1;
