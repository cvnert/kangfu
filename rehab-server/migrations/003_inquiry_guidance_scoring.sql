-- Up, applied idempotently by Store.Init.
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS guidance_json TEXT NOT NULL DEFAULT '{}';
ALTER TABLE submissions ADD COLUMN IF NOT EXISTS inquiry_session_id TEXT UNIQUE REFERENCES inquiry_sessions(id);

-- Down (manual):
-- ALTER TABLE submissions DROP COLUMN IF EXISTS inquiry_session_id;
-- ALTER TABLE inquiry_sessions DROP COLUMN IF EXISTS guidance_json;
