CREATE TABLE IF NOT EXISTS journey_drafts (
 case_id TEXT PRIMARY KEY REFERENCES cases(id) ON DELETE CASCADE,
 revision INTEGER NOT NULL DEFAULT 1, template_json JSONB NOT NULL,
 updated_by TEXT NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS journey_versions (
 id TEXT PRIMARY KEY, case_id TEXT NOT NULL REFERENCES cases(id),
 revision INTEGER NOT NULL, template_json JSONB NOT NULL,
 published_by TEXT NOT NULL, published_at TEXT NOT NULL,
 UNIQUE(case_id, revision)
);
ALTER TABLE assignments ADD COLUMN IF NOT EXISTS journey_version_id TEXT REFERENCES journey_versions(id);
CREATE TABLE IF NOT EXISTS journey_instances (
 id TEXT PRIMARY KEY, assignment_id TEXT NOT NULL REFERENCES assignments(id),
 student_id TEXT NOT NULL REFERENCES students(id),
 state_json JSONB NOT NULL, view_json JSONB NOT NULL,
 version INTEGER NOT NULL DEFAULT 0, stage TEXT NOT NULL,
 created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
 UNIQUE(assignment_id, student_id)
);
CREATE TABLE IF NOT EXISTS journey_requests (
 instance_id TEXT NOT NULL REFERENCES journey_instances(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL, request_json TEXT NOT NULL,
 PRIMARY KEY(instance_id, request_id)
);
ALTER TABLE submissions ALTER COLUMN ai_score DROP NOT NULL;
ALTER TABLE submissions ADD COLUMN IF NOT EXISTS journey_instance_id TEXT REFERENCES journey_instances(id);
CREATE UNIQUE INDEX IF NOT EXISTS journey_submission_module ON submissions(journey_instance_id,module) WHERE journey_instance_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS journey_assignment ON journey_instances(assignment_id,student_id);
