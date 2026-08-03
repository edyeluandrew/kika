-- name: CreateAuthEvent :one
INSERT INTO auth_events (
    user_id,
    event_type,
    email,
    ip_address,
    user_agent,
    metadata
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING id, user_id, event_type, email, ip_address, user_agent, metadata, created_at;

-- name: ListAuthEventsByUser :many
SELECT id, user_id, event_type, email, ip_address, user_agent, metadata, created_at
FROM auth_events
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2;
