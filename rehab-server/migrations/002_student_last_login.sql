-- Applied idempotently by Store.Init on startup.
-- Up: existing students retain NULL until their next successful login.
ALTER TABLE students ADD COLUMN IF NOT EXISTS last_login_at TEXT;

-- Down (manual rollback only):
-- ALTER TABLE students DROP COLUMN IF EXISTS last_login_at;
