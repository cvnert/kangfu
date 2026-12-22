package httpapi

import (
	"encoding/json"
	"net/http"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
	"strings"
)

func exercises(content any) []map[string]any {
	fields, _ := content.(map[string]any)
	raw, _ := fields["exercises"].(string)
	var list []map[string]any
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	return list
}
func publicExercises(fields map[string]any) {
	list := exercises(fields)
	delete(fields, "exercises")
	for _, item := range list {
		delete(item, "reference")
	}
	if len(list) > 0 {
		fields["exercises"] = store.JSON(list)
	}
}
func evaluateExercise(content any, payload map[string]any) bool {
	tasks := exercises(content)
	responses, _ := payload["simulation"].([]any)
	delete(payload, "simulation")
	if len(tasks) == 0 {
		return true
	}
	if len(tasks) != len(responses) {
		return false
	}
	for i, item := range tasks {
		answer, _ := responses[i].(map[string]any)
		reason, _ := answer["analysis"].(string)
		score, ok := answer["value"].(float64)
		if !ok || score < 0 || score > 4 || score != float64(int(score)) || strings.TrimSpace(reason) == "" {
			return false
		}
		item["analysis"] = reason
		item["value"] = score
	}
	payload["simulation"] = tasks
	return true
}
func (s *Server) teachingRequest(w http.ResponseWriter, task string, input any) map[string]any {
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/teaching", map[string]any{"task": task, "input": input})
	if err != nil {
		fail(w, 503, "agent", agentUserMessage(err))
		return nil
	}
	data, _ := result["data"].(map[string]any)
	if data == nil {
		fail(w, 503, "agent", "教学反馈暂不可用")
	}
	return data
}
func (s *Server) studyHelp(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		Text   string
		CaseID string `json:"case_id"`
	}
	if body(r, &input) != nil || strings.TrimSpace(input.Text) == "" || len([]rune(input.Text)) > 12000 {
		fail(w, 422, "input", "请填写 1 至 12000 字教学资料")
		return
	}
	task := "notes"
	if strings.HasSuffix(r.URL.Path, "/suggest") {
		task = "suggest"
	} else if _, allowed := s.canCoach(r, input.CaseID, auth.StudentID(user)); !allowed {
		fail(w, 403, "mode", "当前模式不允许使用带教提示")
		return
	}
	if data := s.teachingRequest(w, task, input.Text); data != nil {
		ok(w, data)
	}
}
func (s *Server) defense(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct{ Answers []string }
	if body(r, &input) != nil {
		fail(w, 422, "answers", "请填写答辩内容")
		return
	}
	var raw, module, title string
	sid := id(r)
	err := s.store.DB.QueryRow(ctx(r), `SELECT s.payload_json,s.module,c.title FROM submissions s JOIN cases c ON c.id=s.case_id
 WHERE s.id=$1 AND s.student_id=$2 AND s.module IN ('assessment','treatment')`, sid, auth.StudentID(user)).Scan(&raw, &module, &title)
	var saved map[string]any
	if err != nil || json.Unmarshal([]byte(raw), &saved) != nil {
		fail(w, 404, "missing", "未找到该评定或治疗记录")
		return
	}
	defense, _ := saved["defense"].(map[string]any)
	if defense != nil && (defense["feedback"] != nil || len(input.Answers) == 0) {
		ok(w, defense)
		return
	}
	material := map[string]any{"module": module, "title": title, "plan": saved}
	if defense == nil {
		if len(input.Answers) > 0 {
			fail(w, 422, "answers", "请先生成答辩题")
			return
		}
		defense = s.teachingRequest(w, "defense", material)
		if defense == nil {
			return
		}
	} else {
		if len(input.Answers) != 3 {
			fail(w, 422, "answers", "请完成三个问题")
			return
		}
		for _, a := range input.Answers {
			if strings.TrimSpace(a) == "" || len([]rune(a)) > 2000 {
				fail(w, 422, "answers", "每题请填写 1 至 2000 字")
				return
			}
		}
		defense["answers"] = input.Answers
		feedback := s.teachingRequest(w, "review", material)
		if feedback == nil {
			return
		}
		defense["feedback"] = feedback["feedback"]
	}
	tag, err := s.store.DB.Exec(ctx(r), `UPDATE submissions SET payload_json=jsonb_set(payload_json::jsonb,'{defense}',$1::jsonb)::text WHERE id=$2 AND payload_json=$3`, store.JSON(defense), sid, raw)
	if err != nil || tag.RowsAffected() != 1 {
		fail(w, 409, "changed", "记录已更新，请刷新后重试")
		return
	}
	ok(w, defense)
}
