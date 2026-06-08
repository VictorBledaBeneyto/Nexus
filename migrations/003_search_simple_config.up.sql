-- 003_search_simple_config.up.sql
-- Switch search_vector from 'english' to 'simple' so Spanish text is matched
-- correctly without English stop-word removal or incorrect stemming.

BEGIN;

-- Drop the English-config generated column and its index
DROP INDEX IF EXISTS messages_search_idx;
ALTER TABLE messages DROP COLUMN search_vector;

-- Recreate with 'simple' config (lowercases + strips punctuation, no stemming/stop-words)
ALTER TABLE messages
    ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (to_tsvector('simple', content)) STORED;

CREATE INDEX messages_search_idx ON messages USING GIN (search_vector);

COMMIT;
