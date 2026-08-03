DROP TABLE IF EXISTS user_sessions;
DROP TABLE IF EXISTS refresh_tokens;

UPDATE schema_migrations_meta
SET schema_version = '000001',
    applied_at = NOW()
WHERE id = 1;
