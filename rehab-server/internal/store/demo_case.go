package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed demo-case.json
var demoCaseJSON []byte

type demoCase struct {
	Title   string            `json:"title"`
	Patient map[string]any    `json:"patient"`
	Content map[string]string `json:"content"`
	Tags    []string          `json:"tags"`
}

func loadDemoCase() (demoCase, error) {
	var value demoCase
	err := json.Unmarshal(demoCaseJSON, &value)
	return value, err
}

const legacyDemoTitle = "脑卒中后右侧偏瘫康复病例"
const legacyDemoPatient = `{"name":"张建国","sex":"男","age":62,"diagnosis":"脑卒中"}`
const legacyDemoContent = `{"chief":"右侧肢体活动不利 2 周","assessment":"建议完成功能、活动和参与三个层面的康复评定。","education":"讲解训练安全和家庭注意事项。"}`

// Repair only the untouched bundled example. Teacher edits and other cases are preserved.
// The complete prior record is retained in audit_logs for rollback.
func (s *Store) upgradeLegacyDemoCase(ctx context.Context) error {
	value, err := loadDemoCase()
	if err != nil {
		return err
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var title, patient, content, tags, updated string
	err = tx.QueryRow(ctx, `SELECT title,patient_json,content_json,tags_json,updated_at FROM cases WHERE id='case_demo' AND title=$1 AND patient_json::jsonb=$2::jsonb AND content_json::jsonb=$3::jsonb AND tags_json::jsonb='["脑卒中","康复评定"]'::jsonb AND NOT EXISTS(SELECT 1 FROM audit_logs WHERE action='expand_builtin_teaching_case' AND resource_id='case_demo') FOR UPDATE`, legacyDemoTitle, legacyDemoPatient, legacyDemoContent).Scan(&title, &patient, &content, &tags, &updated)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	before := map[string]any{"title": title, "patient_json": patient, "content_json": content, "tags_json": tags, "updated_at": updated}
	stamp := time.Now().UTC().Format(time.RFC3339)
	if _, err = tx.Exec(ctx, `INSERT INTO audit_logs(actor_id,action,resource,resource_id,detail_json,created_at) VALUES('system','expand_builtin_teaching_case','cases','case_demo',$1,$2)`, JSON(map[string]any{"before": before, "after": value}), stamp); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE cases SET title=$1,patient_json=$2,content_json=$3,tags_json=$4,updated_at=$5 WHERE id='case_demo'`, value.Title, JSON(value.Patient), JSON(value.Content), JSON(value.Tags), stamp); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
