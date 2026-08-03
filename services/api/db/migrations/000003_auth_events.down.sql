DROP TABLE IF EXISTS auth_events;

UPDATE schema_migrations_meta
SET schema_version = '000002',
    applied_at = NOW()
WHERE id = 1;
