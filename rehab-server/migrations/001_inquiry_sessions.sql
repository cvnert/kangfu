-- up
CREATE TABLE IF NOT EXISTS inquiry_sessions (
  id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL REFERENCES cases(id),
  student_id TEXT NOT NULL REFERENCES students(id),
  status TEXT NOT NULL DEFAULT 'active',
  started_at TEXT NOT NULL,
  ended_at TEXT
);
CREATE TABLE IF NOT EXISTS inquiry_messages (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES inquiry_sessions(id) ON DELETE CASCADE,
  role TEXT NOT NULL,
  content TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_inquiry_messages_session ON inquiry_messages(session_id, created_at);

-- down
-- DROP TABLE IF EXISTS inquiry_messages;
-- DROP TABLE IF EXISTS inquiry_sessions;
