ALTER TABLE assignments ADD COLUMN IF NOT EXISTS exam_minutes INTEGER NOT NULL DEFAULT 0 CHECK (exam_minutes BETWEEN 0 AND 120);
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS exam_assignment_id TEXT REFERENCES assignments(id);
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS exam_expires_at TIMESTAMPTZ;
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS exam_handed_at TIMESTAMPTZ;
CREATE UNIQUE INDEX IF NOT EXISTS inquiry_exam_attempt ON inquiry_sessions (exam_assignment_id, student_id) WHERE exam_assignment_id IS NOT NULL;
