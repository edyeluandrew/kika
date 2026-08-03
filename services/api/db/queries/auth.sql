-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
    user_id,
    token_hash,
    expires_at,
    user_agent,
    ip_address
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING id, user_id, token_hash, expires_at, revoked_at, replaced_by, user_agent, ip_address, created_at;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, token_hash, expires_at, revoked_at, replaced_by, user_agent, ip_address, created_at
FROM refresh_tokens
WHERE token_hash = $1
LIMIT 1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW(),
    replaced_by = sqlc.narg(replaced_by)
WHERE id = $1
  AND revoked_at IS NULL;

-- name: RevokeAllRefreshTokensForUser :exec
UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: CreateUserSession :one
INSERT INTO user_sessions (
    user_id,
    refresh_token_id,
    user_agent,
    ip_address
) VALUES (
    $1, $2, $3, $4
) RETURNING id, user_id, refresh_token_id, last_seen_at, user_agent, ip_address, revoked_at, created_at;

-- name: TouchUserSession :exec
UPDATE user_sessions
SET last_seen_at = NOW()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: TouchUserSessionsByUser :exec
UPDATE user_sessions
SET last_seen_at = NOW()
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: RevokeUserSessionByRefreshToken :exec
UPDATE user_sessions
SET revoked_at = NOW()
WHERE refresh_token_id = $1
  AND revoked_at IS NULL;
