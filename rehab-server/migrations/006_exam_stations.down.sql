DROP INDEX IF EXISTS inquiry_exam_attempt;
ALTER TABLE inquiry_sessions DROP COLUMN IF EXISTS exam_handed_at, DROP COLUMN IF EXISTS exam_expires_at, DROP COLUMN IF EXISTS exam_assignment_id;
ALTER TABLE assignments DROP COLUMN IF EXISTS exam_minutes;
