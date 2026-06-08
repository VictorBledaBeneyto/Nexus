-- 001_init.down.sql — rollback the initial schema

BEGIN;

ALTER TABLE channels DROP CONSTRAINT IF EXISTS channels_last_message_fk;

DROP TABLE IF EXISTS reactions;
DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS channel_members;
DROP TABLE IF EXISTS channels;
DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS notification_pref;
DROP TYPE IF EXISTS channel_type;
DROP TYPE IF EXISTS workspace_role;
DROP TYPE IF EXISTS workspace_plan;

COMMIT;
