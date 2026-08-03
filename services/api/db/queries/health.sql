-- name: PingDatabase :one
SELECT 1::int AS ok;

-- name: GetSchemaVersion :one
SELECT schema_version
FROM schema_migrations_meta
WHERE id = 1;
