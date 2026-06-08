-- 003_search_simple_config.down.sql

BEGIN;

DROP INDEX IF EXISTS messages_search_idx;
ALTER TABLE messages DROP COLUMN search_vector;

ALTER TABLE messages
    ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (to_tsvector('english', content)) STORED;

CREATE INDEX messages_search_idx ON messages USING GIN (search_vector);

COMMIT;
