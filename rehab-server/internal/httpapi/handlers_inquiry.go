package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
)

type inquiryMessageInput struct {
	CaseID    string `json:"case_id"`
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func (s *Server) inquiryHistory(w http.ResponseWriter, r *http.Request, user map[string]any) {
	sessionID := r.PathValue("id")
	studentID := auth.StudentID(user)
	var caseID, status, started, guidanceJSON string
	var examID *string
	var startTurn *int
	if err := s.store.DB.QueryRow(ctx(r), "SELECT case_id,status,started_at,guidance_json,exam_assignment_id,origin_turn FROM inquiry_sessions WHERE id=$1 AND student_id=$2", sessionID, studentID).Scan(&caseID, &status, &started, &guidanceJSON, &examID, &startTurn); err != nil {
		fail(w, 404, "not_found", "问诊会话不存在")
		return
	}
	rows, err := s.store.DB.Query(ctx(r), "SELECT id,role,content,created_at FROM inquiry_messages WHERE session_id=$1 ORDER BY created_at,id", sessionID)
	if err != nil {
		fail(w, 500, "database_error", "读取问诊记录失败")
		return
	}
	defer rows.Close()
	messages := []any{}
	for rows.Next() {
		var idValue, role, content, created string
		if err := rows.Scan(&idValue, &role, &content, &created); err != nil {
			fail(w, 500, "database_error", "读取问诊消息失败")
			return
		}
		messages = append(messages, map[string]any{"id": idValue, "role": role, "text": content, "created_at": created})
	}
	var guidance any
	if examID == nil {
		_ = json.Unmarshal([]byte(guidanceJSON), &guidance)
	}
	ok(w, map[string]any{"id": sessionID, "case_id": caseID, "status": status, "started_at": started, "messages": messages, "start_turn": startTurn, "guidance": guidance})
}

func (s *Server) inquiryMessage(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input inquiryMessageInput
	if body(r, &input) != nil || strings.TrimSpace(input.CaseID) == "" || strings.TrimSpace(input.Message) == "" || len([]rune(input.Message)) > 2000 {
		fail(w, 422, "validation_error", "病例和问诊内容不能为空，且内容不能超过 2000 字")
		return
	}
	studentID := auth.StudentID(user)
	if input.RequestID != "" && (input.SessionID == "" || !inquiryRequestID.MatchString(input.RequestID)) {
		fail(w, 422, "validation_error", "重试请求标识无效")
		return
	}
	if input.SessionID != "" {
		if _, busy := s.inquiryBusy.LoadOrStore(input.SessionID, true); busy {
			fail(w, 409, "inquiry_busy", "上一轮问诊仍在处理，请稍后重试")
			return
		}
		defer s.inquiryBusy.Delete(input.SessionID)
	}
	var title, patient, content, rehabType, disease, tags string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT c.title,c.patient_json,c.content_json,COALESCE(rt.name,''),COALESCE(d.name,''),c.tags_json FROM cases c LEFT JOIN rehab_types rt ON rt.id=c.rehab_type_id LEFT JOIN diseases d ON d.id=c.disease_id WHERE c.id=$1 AND c.status='published'", input.CaseID).Scan(&title, &patient, &content, &rehabType, &disease, &tags); err != nil {
		fail(w, 404, "not_found", "病例不存在或尚未发布")
		return
	}
	sessionID := input.SessionID
	contextJSON := "{}"
	var examID *string
	if sessionID == "" {
		sessionID = newID("inquiry")
		if _, err := s.store.DB.Exec(ctx(r), "INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at) VALUES($1,$2,$3,'active',$4)", sessionID, input.CaseID, studentID, now()); err != nil {
			fail(w, 422, "database_error", "创建问诊会话失败")
			return
		}
	} else {
		var owner, sessionCase, status string
		if err := s.store.DB.QueryRow(ctx(r), "SELECT student_id,case_id,context_json,status,exam_assignment_id FROM inquiry_sessions WHERE id=$1", sessionID).Scan(&owner, &sessionCase, &contextJSON, &status, &examID); err != nil || owner != studentID || sessionCase != input.CaseID {
			fail(w, 404, "not_found", "问诊会话不存在")
			return
		}
		if status != "active" {
			fail(w, 409, "inquiry_ended", "该问诊已结束，请开始新的问诊")
			return
		}
	}
	userMessageID := newID("msg")
	replyID := newID("msg")
	if input.RequestID != "" {
		userMessageID, replyID = inquiryMessageIDs(sessionID, input.RequestID)
		if s.replayInquiry(w, r, sessionID, userMessageID, replyID, strings.TrimSpace(input.Message), examID != nil) {
			return
		}
	}
	questionTime := time.Now().UTC().Format(examTimeFormat)
	query := "INSERT INTO inquiry_messages VALUES($1,$2,'user',$3,$4) ON CONFLICT(id) DO NOTHING"
	if examID != nil {
		query = `WITH open_attempt AS (
			SELECT i.id FROM inquiry_sessions i JOIN assignments a ON a.id=i.exam_assignment_id
			WHERE i.id=$2 AND i.status='active' AND i.exam_handed_at IS NULL
				AND i.exam_expires_at>clock_timestamp() AND a.status='ongoing'
				AND EXISTS (SELECT 1 FROM assignment_classes ac JOIN students st ON st.class_id=ac.class_id
					WHERE ac.assignment_id=a.id AND st.id=i.student_id)
			FOR UPDATE OF i
		) INSERT INTO inquiry_messages SELECT $1,id,'user',$3,$4 FROM open_attempt
		ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content WHERE inquiry_messages.content=EXCLUDED.content`
	}
	saved, err := s.store.DB.Exec(ctx(r), query, userMessageID, sessionID, strings.TrimSpace(input.Message), questionTime)
	if err != nil {
		fail(w, 422, "database_error", "保存问诊内容失败")
		return
	}
	if examID != nil && saved.RowsAffected() == 0 {
		fail(w, 409, "exam_closed", "考站已结束，请交卷")
		return
	}
	// Exclude this exact persisted question, including when retrying an older turn.
	historyRows, err := s.store.DB.Query(ctx(r), "SELECT role,content FROM inquiry_messages WHERE session_id=$1 AND id<>$2 ORDER BY created_at,id", sessionID, userMessageID)
	if err != nil {
		fail(w, 500, "database_error", "读取问诊上下文失败")
		return
	}
	history := []map[string]string{}
	for historyRows.Next() {
		var role, text string
		if scanErr := historyRows.Scan(&role, &text); scanErr == nil {
			history = append(history, map[string]string{"role": role, "text": text})
		}
	}
	historyRows.Close()
	var patientData, contentData, tagsData any
	_ = json.Unmarshal([]byte(patient), &patientData)
	_ = json.Unmarshal([]byte(content), &contentData)
	removeTeacherNotes(contentData)
	if fields, ok := contentData.(map[string]any); ok {
		delete(fields, "educationQuestions")
		delete(fields, "exercises")
	}
	_ = json.Unmarshal([]byte(tags), &tagsData)
	var memory map[string]any
	_ = json.Unmarshal([]byte(contextJSON), &memory)
	if memory == nil {
		memory = map[string]any{}
	}
	agentPayload := map[string]any{"case": map[string]any{"title": title, "rehab_type": rehabType, "disease": disease, "patient": patientData, "content": contentData, "tags": tagsData}, "history": history, "message": input.Message, "memory": memory}
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/inquiry/respond", agentPayload)
	if err != nil {
		fail(w, 503, "agent_unavailable", agentUserMessage(err))
		return
	}
	data, _ := result["data"].(map[string]any)
	reply, _ := data["reply"].(string)
	if strings.TrimSpace(reply) == "" {
		fail(w, 503, "agent_invalid_response", "患者回复为空，请稍后重试")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "保存问诊回复失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	speaker := "patient"
	if data["speaker"] == "family" {
		speaker = "family"
	}
	replyTime := time.Now().UTC().Format(examTimeFormat)
	guidance := data["guidance"]
	if fields, ok := contentData.(map[string]any); ok && (fields["coachMode"] == "independent" || fields["coachMode"] == "ondemand") {
		if g, ok := guidance.(map[string]any); ok {
			guidance = map[string]any{"mood": g["mood"], "trust": g["trust"], "cooperation": g["cooperation"]}
		}
	}
	if examID != nil {
		guidance = nil
	}
	updated, err := tx.Exec(ctx(r), "UPDATE inquiry_sessions SET guidance_json=$1,context_json=$2 WHERE id=$3 AND (exam_assignment_id IS NULL OR exam_handed_at IS NULL)", store.JSON(guidance), store.JSON(data["memory"]), sessionID)
	if err != nil {
		fail(w, 500, "database_error", "保存问诊引导失败")
		return
	}
	if updated.RowsAffected() == 0 {
		fail(w, 409, "exam_closed", "该考站已交卷")
		return
	}
	if _, err := tx.Exec(ctx(r), "INSERT INTO inquiry_messages VALUES($1,$2,$5,$3,$4)", replyID, sessionID, reply, replyTime, speaker); err != nil {
		fail(w, 422, "database_error", "保存患者回复失败")
		return
	}
	if reaction, ok := data["reaction"].(map[string]any); ok && reaction["mood"] != nil {
		_, err = tx.Exec(ctx(r), "INSERT INTO inquiry_reactions(reply_id,question_id,reaction_json,snapshot) VALUES($1,$2,$3,$4)", replyID, userMessageID, store.JSON(reaction), store.JSON(map[string]any{"memory": data["memory"], "guidance": guidance, "gaps": data["guidance"]}))
		if err != nil {
			fail(w, 500, "database_error", "保存本轮患者状态失败，请重试")
			return
		}
	}
	if err := tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存问诊回复失败")
		return
	}
	response := map[string]any{"session_id": sessionID, "message": map[string]any{"id": replyID, "role": speaker, "text": reply, "created_at": replyTime}, "provider": data["provider"], "guidance": guidance}
	if examID != nil {
		response["question_id"] = userMessageID
	}
	ok(w, response)
}

func (s *Server) finishInquiry(w http.ResponseWriter, r *http.Request, user map[string]any) {
	studentID := auth.StudentID(user)
	result, err := s.store.DB.Exec(ctx(r), "UPDATE inquiry_sessions SET status='ended',ended_at=$1 WHERE id=$2 AND student_id=$3 AND exam_assignment_id IS NULL", now(), r.PathValue("id"), studentID)
	if err != nil || result.RowsAffected() == 0 {
		fail(w, 404, "not_found", "问诊会话不存在")
		return
	}
	ok(w, map[string]any{"id": r.PathValue("id"), "status": "ended"})
}
