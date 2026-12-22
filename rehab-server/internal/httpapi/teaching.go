package httpapi

import (
	"net/http"
	"strings"
)

func (s *Server) previewCase(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input struct {
		Case    map[string]any      `json:"case"`
		Memory  map[string]any      `json:"memory"`
		History []map[string]string `json:"history"`
		Message string              `json:"message"`
	}
	if body(r, &input) != nil || strings.TrimSpace(input.Message) == "" || len(input.History) > 100 {
		fail(w, 422, "preview", "请填写问题，试问最多 50 轮")
		return
	}
	content, _ := input.Case["content"].(map[string]any)
	removeTeacherNotes(content)
	delete(content, "educationQuestions")
	delete(content, "exercises")
	if input.Memory == nil {
		input.Memory = map[string]any{}
	}
	if input.History == nil {
		input.History = []map[string]string{}
	}
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/inquiry/respond", input)
	if err != nil {
		fail(w, 503, "model", agentUserMessage(err))
		return
	}
	ok(w, result["data"])
}
func (s *Server) gaps(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), `SELECT i.case_id, q.content, m.content, m.created_at, gap
 FROM inquiry_reactions t JOIN inquiry_messages m ON m.id=t.reply_id JOIN inquiry_messages q ON q.id=t.question_id
 JOIN inquiry_sessions i ON i.id=m.session_id
 CROSS JOIN LATERAL jsonb_array_elements_text(COALESCE(t.snapshot::jsonb->'gaps',t.snapshot::jsonb->'guidance')->'missing_case_data') AS gap
 WHERE i.origin_id IS NULL ORDER BY m.created_at DESC LIMIT 1000`)
	if err != nil {
		fail(w, 500, "database_error", "反馈读取失败")
		return
	}
	defer rows.Close()
	data := []map[string]string{}
	for rows.Next() {
		var id, question, reply, at, gap string
		if err = rows.Scan(&id, &question, &reply, &at, &gap); err != nil {
			fail(w, 500, "database_error", "反馈读取失败")
			return
		}
		data = append(data, map[string]string{"id": id, "question": question, "reply": reply, "at": at, "gap": gap})
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "反馈读取失败")
		return
	}
	ok(w, data)
}
