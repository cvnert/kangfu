package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"rehab-platform/server/internal/auth"
)

type Store struct{ DB *pgxpool.Pool }

//go:embed 006_exam_stations.up.sql
var examStationsSchema string

//go:embed 007_teaching_workflow.sql
var teachingWorkflowSchema string

//go:embed 008_rehab_journey.sql
var journeySchema string

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{DB: pool}, nil
}
func (s *Store) Close() { s.DB.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, username TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL, role TEXT NOT NULL, display_name TEXT NOT NULL, student_id TEXT, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS semesters (id TEXT PRIMARY KEY, name TEXT NOT NULL, academic_year TEXT NOT NULL, term TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 0, is_archived INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, archived_at TEXT);
CREATE TABLE IF NOT EXISTS classes (id TEXT PRIMARY KEY, name TEXT NOT NULL, grade TEXT, major TEXT, teacher TEXT, semester_id TEXT NOT NULL REFERENCES semesters(id), is_archived INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS students (id TEXT PRIMARY KEY, sid TEXT UNIQUE NOT NULL, name TEXT NOT NULL, sex TEXT, class_id TEXT NOT NULL REFERENCES classes(id), semester_id TEXT NOT NULL REFERENCES semesters(id), status TEXT NOT NULL DEFAULT 'active', password_hash TEXT NOT NULL, created_at TEXT NOT NULL);
ALTER TABLE students ADD COLUMN IF NOT EXISTS last_login_at TEXT;
CREATE TABLE IF NOT EXISTS rehab_types (id TEXT PRIMARY KEY, name TEXT UNIQUE NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0, enabled INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS diseases (id TEXT PRIMARY KEY, rehab_type_id TEXT NOT NULL REFERENCES rehab_types(id), name TEXT NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0, UNIQUE(rehab_type_id, name));
CREATE TABLE IF NOT EXISTS cases (id TEXT PRIMARY KEY, title TEXT NOT NULL, rehab_type_id TEXT NOT NULL REFERENCES rehab_types(id), disease_id TEXT NOT NULL REFERENCES diseases(id), difficulty TEXT NOT NULL, source TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'draft', patient_json TEXT NOT NULL, content_json TEXT NOT NULL, tags_json TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS assignments (id TEXT PRIMARY KEY, title TEXT NOT NULL, case_id TEXT NOT NULL REFERENCES cases(id), semester_id TEXT NOT NULL REFERENCES semesters(id), deadline TEXT, status TEXT NOT NULL DEFAULT 'ongoing', created_by TEXT NOT NULL, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS assignment_classes (assignment_id TEXT NOT NULL REFERENCES assignments(id) ON DELETE CASCADE, class_id TEXT NOT NULL REFERENCES classes(id), PRIMARY KEY(assignment_id, class_id));
CREATE TABLE IF NOT EXISTS dimensions (id TEXT PRIMARY KEY, module TEXT NOT NULL, name TEXT NOT NULL, max_score REAL NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0, enabled INTEGER NOT NULL DEFAULT 1, UNIQUE(module, name));
CREATE TABLE IF NOT EXISTS grading_rules (id INTEGER PRIMARY KEY CHECK(id = 1), rules_json TEXT NOT NULL, updated_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS submissions (id TEXT PRIMARY KEY, assignment_id TEXT REFERENCES assignments(id), case_id TEXT NOT NULL REFERENCES cases(id), student_id TEXT NOT NULL REFERENCES students(id), module TEXT NOT NULL, payload_json TEXT NOT NULL, dimensions_json TEXT NOT NULL, suggestions_json TEXT NOT NULL, ai_score REAL NOT NULL, teacher_score REAL, elapsed_seconds INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'submitted', submitted_at TEXT NOT NULL, adjusted_by TEXT, adjusted_at TEXT, adjustment_reason TEXT);
CREATE TABLE IF NOT EXISTS education_sessions (
 id TEXT PRIMARY KEY, student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
 case_id TEXT NOT NULL REFERENCES cases(id) ON DELETE CASCADE, assignment_id TEXT REFERENCES assignments(id) ON DELETE CASCADE,
 state_json TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 0, started_at TEXT NOT NULL,
 submission_id TEXT UNIQUE REFERENCES submissions(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS inquiry_sessions (id TEXT PRIMARY KEY, case_id TEXT NOT NULL REFERENCES cases(id), student_id TEXT NOT NULL REFERENCES students(id), status TEXT NOT NULL DEFAULT 'active', started_at TEXT NOT NULL, ended_at TEXT);
CREATE TABLE IF NOT EXISTS inquiry_messages (id TEXT PRIMARY KEY, session_id TEXT NOT NULL REFERENCES inquiry_sessions(id) ON DELETE CASCADE, role TEXT NOT NULL, content TEXT NOT NULL, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS inquiry_reactions (
    reply_id TEXT PRIMARY KEY REFERENCES inquiry_messages(id) ON DELETE CASCADE,
    question_id TEXT NOT NULL REFERENCES inquiry_messages(id) ON DELETE CASCADE,
    reaction_json TEXT NOT NULL
);
ALTER TABLE inquiry_reactions ADD COLUMN IF NOT EXISTS snapshot TEXT;
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS origin_id TEXT;
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS origin_turn INTEGER;
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS guidance_json TEXT NOT NULL DEFAULT '{}';
ALTER TABLE inquiry_sessions ADD COLUMN IF NOT EXISTS context_json TEXT NOT NULL DEFAULT '{}';
ALTER TABLE submissions ADD COLUMN IF NOT EXISTS inquiry_session_id TEXT UNIQUE REFERENCES inquiry_sessions(id);
CREATE TABLE IF NOT EXISTS coaching_counts(student_id TEXT REFERENCES students(id) ON DELETE CASCADE,case_id TEXT REFERENCES cases(id) ON DELETE CASCADE,module TEXT,uses INTEGER NOT NULL, PRIMARY KEY(student_id,case_id,module));
CREATE TABLE IF NOT EXISTS audit_logs (id BIGSERIAL PRIMARY KEY, actor_id TEXT NOT NULL, action TEXT NOT NULL, resource TEXT NOT NULL, resource_id TEXT, detail_json TEXT NOT NULL, created_at TEXT NOT NULL);
`

func (s *Store) Init(ctx context.Context) error {
	for _, statement := range splitSQL(schema) {
		if _, err := s.DB.Exec(ctx, statement); err != nil {
			return err
		}
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, statement := range splitSQL(examStationsSchema + teachingWorkflowSchema + journeySchema) {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return fmt.Errorf("initialize exam stations: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.seed(ctx)
}

func splitSQL(script string) []string {
	out := []string{}
	for _, part := range stringsSplit(script, ";") {
		if len(part) > 0 {
			out = append(out, part)
		}
	}
	return out
}
func stringsSplit(value, sep string) []string {
	result := []string{}
	start := 0
	for {
		index := indexOf(value[start:], sep)
		if index < 0 {
			result = append(result, value[start:])
			break
		}
		result = append(result, value[start:start+index])
		start += index + len(sep)
	}
	return result
}
func indexOf(value, needle string) int {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

func (s *Store) seed(ctx context.Context) error {
	var count int
	if err := s.DB.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return s.upgradeLegacyDemoCase(ctx)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.DB.Exec(ctx, "INSERT INTO semesters VALUES($1,$2,$3,$4,1,0,$5,NULL)", "sem_demo", "2026-2027学年第一学期", "2026-2027", "第一学期", now)
	if err != nil {
		return err
	}
	for _, row := range [][2]string{{"cls_demo", "康复治疗学2601班"}, {"cls_demo2", "康复治疗学2602班"}} {
		if _, err = s.DB.Exec(ctx, "INSERT INTO classes VALUES($1,$2,$3,$4,$5,$6,0,$7)", row[0], row[1], "2026级", "康复治疗学", "王老师", "sem_demo", now); err != nil {
			return err
		}
	}
	for _, row := range [][6]string{{"usr_teacher", "teacher", auth.HashPassword("123456"), "teacher", "王老师", ""}, {"usr_admin", "admin", auth.HashPassword("123456"), "admin", "系统管理员", ""}} {
		if _, err = s.DB.Exec(ctx, "INSERT INTO users VALUES($1,$2,$3,$4,$5,NULL,$6)", row[0], row[1], row[2], row[3], row[4], now); err != nil {
			return err
		}
	}
	for i, row := range [][2]string{{"type_neuro", "神经康复"}, {"type_msk", "肌肉骨骼康复"}, {"type_ger", "老年康复"}, {"type_vis", "内脏康复"}} {
		if _, err = s.DB.Exec(ctx, "INSERT INTO rehab_types VALUES($1,$2,$3,1)", row[0], row[1], i+1); err != nil {
			return err
		}
	}
	for i, row := range [][3]string{{"dis_stroke", "type_neuro", "脑卒中"}, {"dis_fracture", "type_msk", "骨折术后"}, {"dis_copd", "type_vis", "慢阻肺"}, {"dis_fall", "type_ger", "跌倒后功能下降"}} {
		if _, err = s.DB.Exec(ctx, "INSERT INTO diseases VALUES($1,$2,$3,$4)", row[0], row[1], row[2], i+1); err != nil {
			return err
		}
	}
	for i, row := range [][3]string{{"stu_1", "20260001", "张同学"}, {"stu_2", "20260002", "李同学"}} {
		if _, err = s.DB.Exec(ctx, "INSERT INTO students(id,sid,name,sex,class_id,semester_id,status,password_hash,created_at) VALUES($1,$2,$3,'女','cls_demo','sem_demo','active',$4,$5)", row[0], row[1], row[2], auth.HashPassword("123456"), now); err != nil {
			return err
		}
		if _, err = s.DB.Exec(ctx, "INSERT INTO users VALUES($1,$2,$3,'student',$4,$5,$6)", fmt.Sprintf("usr_student_%d", i+1), row[1], auth.HashPassword("123456"), row[2], row[0], now); err != nil {
			return err
		}
	}
	demo, err := loadDemoCase()
	if err != nil {
		return err
	}
	if _, err = s.DB.Exec(ctx, "INSERT INTO cases VALUES($1,$2,'type_neuro','dis_stroke','进阶','manual','published',$3,$4,$5,$6,$7,$7)", "case_demo", demo.Title, JSON(demo.Patient), JSON(demo.Content), JSON(demo.Tags), "usr_teacher", now); err != nil {
		return err
	}
	defaults := map[string][][2]any{"inquiry": {{"信息采集完整性", 30}, {"问诊条理性", 25}, {"沟通技巧", 25}, {"人文关怀", 20}}, "assessment": {{"评定项目选择", 30}, {"操作规范", 25}, {"结果判读", 25}, {"记录完整性", 20}}, "treatment": {{"目标设定", 25}, {"治疗手段选择", 30}, {"剂量与频次", 25}, {"计划完整性", 20}}, "education": {{"内容准确性", 30}, {"表达通俗性", 25}, {"要点覆盖度", 25}, {"沟通态度", 20}}}
	for module, rows := range defaults {
		for i, row := range rows {
			if _, err = s.DB.Exec(ctx, "INSERT INTO dimensions VALUES($1,$2,$3,$4,$5,1)", fmt.Sprintf("dim_%s_%d", module, i), module, row[0], row[1], i); err != nil {
				return err
			}
		}
	}
	rules := `{"weights":{"inquiry":0.3,"assessment":0.25,"treatment":0.25,"education":0.2},"passLine":60,"excellentLine":85,"takeRule":"latest"}`
	_, err = s.DB.Exec(ctx, "INSERT INTO grading_rules VALUES(1,$1,$2)", rules, now)
	return err
}

func JSON(value any) string { raw, _ := json.Marshal(value); return string(raw) }
