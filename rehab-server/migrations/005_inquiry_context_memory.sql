-- Up: derived model memory; complete source messages remain in inquiry_messages.
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS context_json TEXT NOT NULL DEFAULT '{}';

-- Down (manual, loses only regenerable summaries):
-- ALTER TABLE inquiry_sessions DROP COLUMN IF EXISTS context_json;
