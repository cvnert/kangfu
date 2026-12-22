-- Optional rollback of the bundled teaching-case data upgrade.
-- The upgrade itself is implemented by upgradeLegacyDemoCase using demo-case.json.
-- Restore only if the current content still equals the upgrade; preserve later teacher edits.
-- Keep its audit entry so subsequent starts do not reapply the upgrade.
BEGIN;
WITH change AS (
  SELECT detail_json::jsonb AS detail
  FROM audit_logs
  WHERE action='expand_builtin_teaching_case' AND resource_id='case_demo'
  ORDER BY id DESC LIMIT 1
)
UPDATE cases AS c
SET title=change.detail->'before'->>'title',
    patient_json=change.detail->'before'->>'patient_json',
    content_json=change.detail->'before'->>'content_json',
    tags_json=change.detail->'before'->>'tags_json',
    updated_at=change.detail->'before'->>'updated_at'
FROM change
WHERE c.id='case_demo'
  AND c.title=change.detail->'after'->>'title'
  AND c.patient_json::jsonb=change.detail->'after'->'patient'
  AND c.content_json::jsonb=change.detail->'after'->'content'
  AND c.tags_json::jsonb=change.detail->'after'->'tags';
COMMIT;
