package httpapi

import (
	"encoding/json"
	"net/http"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
	"strings"
)

func (s *Server) comment(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var request struct {
		Index *int
		Text  string
	}
	if body(r, &request) != nil || request.Index == nil || *request.Index < 0 || strings.TrimSpace(request.Text) == "" || len([]rune(request.Text)) > 1200 {
		fail(w, 422, "comment", "请填写 1 至 1200 字批注")
		return
	}
	c := ctx(r)
	sid := id(r)
	tx, err := s.store.DB.Begin(c)
	if err != nil {
		fail(w, 500, "db", "无法保存批注")
		return
	}
	defer tx.Rollback(c)
	var student, raw string
	var payload struct {
		Messages []map[string]any
		Comments []map[string]any
	}
	if tx.QueryRow(c, "SELECT student_id,payload_json FROM submissions WHERE id=$1 AND module='inquiry' FOR UPDATE", sid).Scan(&student, &raw) != nil || json.Unmarshal([]byte(raw), &payload) != nil || *request.Index >= len(payload.Messages) {
		fail(w, 404, "record", "问诊记录不存在")
		return
	}
	role := "teacher"
	if user["role"] == "student" {
		if student != auth.StudentID(user) {
			fail(w, 403, "owner", "仅可回复本人的批注")
			return
		}
		role = "student"
		found := false
		for _, item := range payload.Comments {
			if item["role"] == "teacher" && item["index"] == float64(*request.Index) {
				found = true
			}
		}
		if !found {
			fail(w, 422, "missing", "该句暂无教师批注")
			return
		}
	}
	payload.Comments = append(payload.Comments, map[string]any{"role": role, "index": *request.Index, "text": strings.TrimSpace(request.Text), "time": now()})
	_, err = tx.Exec(c, `UPDATE submissions SET payload_json=jsonb_set(payload_json::jsonb,'{comments}',$1::jsonb)::text WHERE id=$2`, store.JSON(payload.Comments), sid)
	if err == nil && role == "teacher" {
		err = notifyStudent(c, tx, student, "comment", "老师添加了作答批注", request.Text, "/student/records/"+sid, newID("comment"))
	}
	if err != nil || tx.Commit(c) != nil {
		fail(w, 500, "db", "保存批注失败")
		return
	}
	ok(w, payload.Comments)
}
func (s *Server) coach(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		CaseID   string `json:"case_id"`
		Module   string
		Question string
		Session  string
		History  []map[string]string
	}
	if body(r, &input) != nil || len(input.History) > 8 || strings.TrimSpace(input.Question) == "" || len([]rune(input.Question)) > 1000 {
		fail(w, 422, "input", "请填写 1 至 1000 字问题")
		return
	}
	c := ctx(r)
	student := auth.StudentID(user)
	title, allowed := s.canCoach(r, input.CaseID, student)
	if !allowed {
		fail(w, 403, "mode", "当前模式不允许使用带教提示")
		return
	}
	history := []map[string]string{}
	if input.Session != "" {
		rows, err := s.store.DB.Query(c, `SELECT role,content FROM inquiry_messages WHERE session_id IN(SELECT id FROM inquiry_sessions WHERE student_id=$1 AND case_id=$2 AND id=$3 AND exam_assignment_id IS NULL) ORDER BY created_at DESC,id DESC LIMIT 10`, student, input.CaseID, input.Session)
		if err != nil {
			fail(w, 500, "db", "无法加载上下文")
			return
		}
		for rows.Next() {
			var role, text string
			if rows.Scan(&role, &text) == nil {
				history = append([]map[string]string{{"role": role, "text": text}}, history...)
			}
		}
		rows.Close()
	}
	data := s.teachingRequest(w, "coach", map[string]any{"title": title, "module": input.Module, "history": history, "discussion": input.History, "question": input.Question})
	if data == nil {
		return
	}
	var count int
	if err := s.store.DB.QueryRow(c, `INSERT INTO coaching_counts(student_id,case_id,module,uses) VALUES($1,$2,$3,1)
 ON CONFLICT(student_id,case_id,module) DO UPDATE SET uses=coaching_counts.uses+1 RETURNING uses`, student, input.CaseID, input.Module).Scan(&count); err != nil {
		fail(w, 500, "db", "带教记录未保存")
		return
	}
	data["uses"] = count
	ok(w, data)
}

func (s *Server) canCoach(r *http.Request, caseID, student string) (string, bool) {
	var mode, title string
	if s.store.DB.QueryRow(ctx(r), `SELECT COALESCE(content_json::jsonb->>'coachMode','guided'),title FROM cases WHERE id=$1 AND status='published'
 AND NOT EXISTS (SELECT 1 FROM inquiry_sessions WHERE student_id=$2 AND exam_assignment_id IS NOT NULL AND status='active' AND exam_expires_at>clock_timestamp())`, caseID, student).Scan(&mode, &title) != nil || mode == "independent" {
		return "", false
	}
	return title, true
}
