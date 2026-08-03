DROP TABLE IF EXISTS watch_room_members;
DROP TABLE IF EXISTS watch_rooms;

UPDATE schema_migrations_meta
SET schema_version = '000005',
    applied_at = NOW()
WHERE id = 1;
