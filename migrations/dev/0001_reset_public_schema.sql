-- Development-only reset. This permanently deletes every object and all data
-- in the public schema. Ent recreates the application tables on startup.
BEGIN;

DROP SCHEMA public CASCADE;
CREATE SCHEMA public;

COMMIT;
