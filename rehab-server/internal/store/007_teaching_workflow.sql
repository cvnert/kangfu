CREATE TABLE IF NOT EXISTS revision_requests (
 id TEXT PRIMARY KEY,
 original_id TEXT NOT NULL UNIQUE REFERENCES submissions(id) ON DELETE CASCADE,
 student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
 teacher_id TEXT NOT NULL REFERENCES users(id),
 reason TEXT NOT NULL,
 deadline TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 completed_id TEXT UNIQUE REFERENCES submissions(id) ON DELETE SET NULL,
 completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS revision_student_idx ON revision_requests(student_id,created_at DESC);
CREATE TABLE IF NOT EXISTS training_records (
 id TEXT PRIMARY KEY,
 student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
 module TEXT NOT NULL,
 topic TEXT NOT NULL,
 question_json TEXT NOT NULL,
 favorite BOOLEAN NOT NULL DEFAULT false,
 mastered BOOLEAN NOT NULL DEFAULT false,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS training_student_idx ON training_records(student_id,created_at DESC);
CREATE TABLE IF NOT EXISTS training_attempts (
 id TEXT PRIMARY KEY,
 record_id TEXT NOT NULL REFERENCES training_records(id) ON DELETE CASCADE,
 choice INTEGER NOT NULL CHECK(choice BETWEEN 0 AND 3),
 correct BOOLEAN NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX IF NOT EXISTS training_attempt_record_idx ON training_attempts(record_id,created_at DESC);
CREATE TABLE IF NOT EXISTS announcements (
 id TEXT PRIMARY KEY,
 title TEXT NOT NULL,
 content TEXT NOT NULL,
 author_id TEXT NOT NULL REFERENCES users(id),
 class_ids TEXT[] NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS notifications (
 id TEXT PRIMARY KEY,
 recipient_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 kind TEXT NOT NULL,
 title TEXT NOT NULL,
 content TEXT NOT NULL,
 link TEXT NOT NULL,
 event_key TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 read_at TIMESTAMPTZ,
 UNIQUE(recipient_id,event_key)
);
CREATE INDEX IF NOT EXISTS notification_inbox_idx ON notifications(recipient_id,created_at DESC);
