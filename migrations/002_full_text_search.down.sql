-- 002_full_text_search.down.sql

BEGIN;

DROP INDEX IF EXISTS messages_search_idx;
ALTER TABLE messages DROP COLUMN IF EXISTS search_vector;

COMMIT;
