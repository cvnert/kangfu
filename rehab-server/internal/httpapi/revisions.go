package httpapi

import (
	"fmt"
	"net/http"
	"rehab-platform/server/internal/auth"
	"strings"
	"time"
)

type revisionInfo struct {
	ID           string    `json:"id"`
	OriginalID   string    `json:"original_id"`
	StudentID    string    `json:"student_id"`
	TeacherID    string    `json:"teacher_id"`
	Reason       string    `json:"reason"`
	Deadline     time.Time `json:"deadline"`
	CreatedAt    time.Time `json:"created_at"`
	CompletedID  *string   `json:"completed_id"`
	CaseID       string    `json:"case_id"`
	Module       string    `json:"module"`
	AssignmentID *string   `json:"assignment_id"`
}

const revisionSelect = `SELECT r.id,r.original_id,r.student_id,r.teacher_id,r.reason,r.deadline,r.created_at,r.completed_id,s.case_id,s.module,s.assignment_id FROM revision_requests r JOIN submissions s ON s.id=r.original_id`

type revisionScanner interface{ Scan(...any) error }

func scanRevision(row revisionScanner) (revisionInfo, error) {
	var v revisionInfo
	err := row.Scan(&v.ID, &v.OriginalID, &v.StudentID, &v.TeacherID, &v.Reason, &v.Deadline, &v.CreatedAt, &v.CompletedID, &v.CaseID, &v.Module, &v.AssignmentID)
	return v, err
}
func (s *Server) revisions(w http.ResponseWriter, r *http.Request, user map[string]any) {
	teacher := user["role"] == "teacher" || user["role"] == "admin"
	rows, err := s.store.DB.Query(ctx(r), revisionSelect+` WHERE ($1 OR r.student_id=$2) ORDER BY r.created_at DESC`, teacher, auth.StudentID(user))
	if err != nil {
		fail(w, 500, "database_error", "读取修改任务失败")
		return
	}
	defer rows.Close()
	items := []revisionInfo{}
	for rows.Next() {
		v, err := scanRevision(rows)
		if err != nil {
			fail(w, 500, "database_error", "读取修改任务失败")
			return
		}
		items = append(items, v)
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "读取修改任务失败")
		return
	}
	ok(w, items)
}
func (s *Server) activeRevision(r *http.Request, key, student, caseID, module string, assignment *string) (revisionInfo, bool) {
	v, err := scanRevision(s.store.DB.QueryRow(ctx(r), revisionSelect+` WHERE r.id=$1 AND r.student_id=$2`, key, student))
	sameAssignment := (v.AssignmentID == nil && assignment == nil) || (v.AssignmentID != nil && assignment != nil && *v.AssignmentID == *assignment)
	return v, err == nil && v.CompletedID == nil && v.Deadline.After(time.Now()) && v.CaseID == caseID && v.Module == module && sameAssignment
}
func (s *Server) requestRevision(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var in struct {
		Reason   string `json:"reason"`
		Deadline string `json:"deadline"`
	}
	deadline, err := time.Parse(time.RFC3339, "")
	if body(r, &in) == nil {
		deadline, err = time.Parse(time.RFC3339, in.Deadline)
	}
	if err != nil || !deadline.After(time.Now()) || strings.TrimSpace(in.Reason) == "" || len([]rune(in.Reason)) > 2000 {
		fail(w, 422, "validation_error", "请填写修改要求和将来的重交截止时间，要求最多2000字")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "创建修改任务失败")
		return
	}
	defer tx.Rollback(ctx(r))
	var student, caseID, module, status string
	var minutes int
	var journey *string
	err = tx.QueryRow(ctx(r), `SELECT s.student_id,s.case_id,s.module,c.status,COALESCE(a.exam_minutes,0),s.journey_instance_id FROM submissions s JOIN cases c ON c.id=s.case_id LEFT JOIN assignments a ON a.id=s.assignment_id WHERE s.id=$1 FOR UPDATE OF s`, id(r)).Scan(&student, &caseID, &module, &status, &minutes, &journey)
	if err != nil {
		fail(w, 404, "not_found", "提交记录不存在")
		return
	}
	if journey != nil {
		fail(w, 422, "journey_immutable", "连续实训保留阶段证据，可重新下发训练用于再次练习")
		return
	}
	if minutes > 0 {
		fail(w, 422, "exam_immutable", "限时考站保留原考试记录，请另行安排练习")
		return
	}
	if status != "published" {
		fail(w, 422, "case_unpublished", "请先发布该病例再安排修改")
		return
	}
	key := newID("revision")
	// Pending requests can be updated or extended. Completed requests stay immutable.
	err = tx.QueryRow(ctx(r), `INSERT INTO revision_requests(id,original_id,student_id,teacher_id,reason,deadline) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(original_id) DO UPDATE SET reason=EXCLUDED.reason,deadline=EXCLUDED.deadline,teacher_id=EXCLUDED.teacher_id
 WHERE revision_requests.completed_id IS NULL RETURNING id`, key, id(r), student, fmt.Sprint(user["sub"]), strings.TrimSpace(in.Reason), deadline).Scan(&key)
	if err != nil {
		fail(w, 409, "completed", "这次修改已提交，请从新作答继续批阅")
		return
	}
	if notifyStudent(ctx(r), tx, student, "revision", "老师要求修改作答", in.Reason, "/student/revisions", newID("revision_event")) != nil || tx.Commit(ctx(r)) != nil {
		fail(w, 500, "database_error", "保存修改任务失败")
		return
	}
	ok(w, map[string]string{"id": key})
}
