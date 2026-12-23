package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
)

type agentServiceError struct{ message string }

func (e *agentServiceError) Error() string { return e.message }
func agentUserMessage(err error) string {
	var serviceErr *agentServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr.message
	}
	var timeout interface{ Timeout() bool }
	if errors.As(err, &timeout) && timeout.Timeout() {
		return "模型生成超时，问诊记录已保留，请重试评分"
	}
	return "评分或问诊服务连接失败，记录已保留，请稍后重试"
}

func agentRequest(url string, payload any) (map[string]any, error) {
	raw, _ := json.Marshal(payload)
	request, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	request.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 90 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		var failure struct {
			Detail string `json:"detail"`
		}
		_ = json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&failure)
		// Agent details are curated messages, never raw provider response bodies.
		log.Printf("agent_failure status=%d detail=%q", response.StatusCode, failure.Detail)
		if failure.Detail != "" && len([]rune(failure.Detail)) < 300 {
			return nil, &agentServiceError{message: failure.Detail}
		}
		return nil, fmt.Errorf("agent status %d", response.StatusCode)
	}
	result := map[string]any{}
	if err = json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Server) createSubmission(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		RevisionID     string         `json:"revision_id"`
		AssignmentID   *string        `json:"assignment_id"`
		CaseID         string         `json:"case_id"`
		Module         string         `json:"module"`
		Payload        map[string]any `json:"payload"`
		ElapsedSeconds int            `json:"elapsed_seconds"`
	}
	if body(r, &input) != nil || input.CaseID == "" || (input.Module != "inquiry" && input.Module != "assessment" && input.Module != "treatment" && input.Module != "education") || input.ElapsedSeconds < 0 {
		fail(w, 422, "validation_error", "病例和环节不能为空")
		return
	}
	delete(input.Payload, "revision_of")
	delete(input.Payload, "defense")
	delete(input.Payload, "comments")
	delete(input.Payload, "coachUses")
	delete(input.Payload, "origin")
	delete(input.Payload, "originTurn")
	if input.AssignmentID != nil {
		var journey bool
		if s.store.DB.QueryRow(ctx(r), "SELECT journey_version_id IS NOT NULL FROM assignments WHERE id=$1", *input.AssignmentID).Scan(&journey) == nil && journey {
			fail(w, 422, "journey_required", "请从连续实训入口完成该作业，由教师复核证据后记录成绩")
			return
		}
	}
	delete(input.Payload, "journey_id")
	delete(input.Payload, "journey")
	studentID := auth.StudentID(user)
	var revision revisionInfo
	if input.RevisionID != "" {
		if _, busy := s.revisionBusy.LoadOrStore(input.RevisionID, true); busy {
			fail(w, 409, "busy", "正在提交修改，请稍后查看结果")
			return
		}
		defer s.revisionBusy.Delete(input.RevisionID)
		existing, err := scanRevision(s.store.DB.QueryRow(ctx(r), revisionSelect+` WHERE r.id=$1 AND r.student_id=$2`, input.RevisionID, studentID))
		if err == nil && existing.CompletedID != nil {
			ok(w, map[string]string{"id": *existing.CompletedID})
			return
		}
		var allowed bool
		revision, allowed = s.activeRevision(r, input.RevisionID, studentID, input.CaseID, input.Module, input.AssignmentID)
		if !allowed {
			fail(w, 403, "revision_unavailable", "修改任务不存在、不匹配或已超过重交期限")
			return
		}
	}

	sessionID, _ := input.Payload["session_id"].(string)

	if input.RevisionID != "" && (input.Module == "inquiry" || input.Module == "education") {
		var fresh bool
		if input.Module == "inquiry" {
			_ = s.store.DB.QueryRow(ctx(r), `SELECT started_at::timestamptz >= date_trunc('second',$2::timestamptz) AND NOT EXISTS(SELECT 1 FROM submissions WHERE inquiry_session_id=$1) FROM inquiry_sessions WHERE id=$1 AND student_id=$3`, sessionID, revision.CreatedAt, studentID).Scan(&fresh)
		} else {
			_ = s.store.DB.QueryRow(ctx(r), `SELECT started_at::timestamptz >= date_trunc('second',$2::timestamptz) AND submission_id IS NULL FROM education_sessions WHERE id=$1 AND student_id=$3`, sessionID, revision.CreatedAt, studentID).Scan(&fresh)
		}
		if !fresh {
			fail(w, 422, "revision_session", "请从修改任务开始新的对话后重交")
			return
		}
	}
	var stationMinutes int
	if input.AssignmentID != nil {
		var assignmentCase, status string
		var deadline *string
		var assigned bool
		err := s.store.DB.QueryRow(ctx(r), `SELECT a.case_id,a.status,a.deadline,a.exam_minutes,EXISTS(SELECT 1 FROM assignment_classes ac JOIN students st ON st.class_id=ac.class_id WHERE ac.assignment_id=a.id AND st.id=$2) FROM assignments a WHERE a.id=$1`, *input.AssignmentID, studentID).Scan(&assignmentCase, &status, &deadline, &stationMinutes, &assigned)
		if err != nil || !assigned || assignmentCase != input.CaseID {
			fail(w, 403, "forbidden", "该作业未分配给当前学生或病例不匹配")
			return
		}
		if input.RevisionID != "" && stationMinutes > 0 {
			fail(w, 422, "exam_immutable", "考站不支持退回修改")
			return
		}
		if stationMinutes > 0 && (input.Module != "inquiry" || sessionID == "") {
			fail(w, 422, "exam_session_required", "请先进入问诊考站再交卷")
			return
		}
		if input.RevisionID == "" && stationMinutes == 0 && status != "ongoing" {
			fail(w, 422, "assignment_closed", "该作业已结束，不能继续提交")
			return
		}
		if input.RevisionID == "" && stationMinutes == 0 && deadline != nil {
			if end, err := time.Parse(time.RFC3339, *deadline); err == nil && time.Now().After(end) {
				fail(w, 422, "assignment_expired", "作业已超过截止时间")
				return
			}
		}
	}
	var title, content, patient string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT title,content_json,patient_json FROM cases WHERE id=$1 AND (status='published' OR $2)", input.CaseID, stationMinutes > 0).Scan(&title, &content, &patient); err != nil {
		fail(w, 404, "not_found", "病例不存在或尚未发布")
		return
	}
	var education *educationSession
	if input.Module == "education" {
		if sessionID == "" {
			fail(w, 422, "education_required", "请进入宣教会话并完成至少一轮对话")
			return
		}
		if _, busy := s.educationBusy.LoadOrStore(sessionID, true); busy {
			fail(w, 409, "busy", "正在处理宣教，请稍后重试")
			return
		}
		defer s.educationBusy.Delete(sessionID)
		education = s.readEducation(w, r, educationScope{input.CaseID, input.AssignmentID, sessionID}, studentID)
		if education == nil {
			return
		}
		if education.Submission != "" {
			ok(w, map[string]any{"id": education.Submission})
			return
		}
		version, valid := input.Payload["version"].(float64)
		if !valid || len(education.Transcript) == 0 || version != float64(len(education.Transcript)) {
			fail(w, 409, "conflict", "请刷新并确认最新的宣教对话后提交")
			return
		}
		dialogue := make([]map[string]string, len(education.Transcript))
		for i, t := range education.Transcript {
			dialogue[i] = map[string]string{"role": t.Role, "question": t.Question, "answer": t.Answer, "reply": t.Reply}
		}
		input.Payload = map[string]any{"transcript": dialogue, "goals": education.Goals}
	}
	var inquirySession *string
	var timeline []map[string]any
	blankExam := false
	if input.Module == "inquiry" {
		if sessionID != "" {
			var sessionCase string
			var stationID, origin *string
			var originTurn *int
			if err := s.store.DB.QueryRow(ctx(r), "SELECT case_id,exam_assignment_id,origin_id,origin_turn FROM inquiry_sessions WHERE id=$1 AND student_id=$2", sessionID, studentID).Scan(&sessionCase, &stationID, &origin, &originTurn); err != nil || sessionCase != input.CaseID {
				fail(w, 404, "not_found", "问诊会话不存在")
				return
			}
			if origin != nil && input.AssignmentID != nil {
				fail(w, 422, "practice_only", "重练仅作为自主练习保存")
				return
			}
			if (stationID != nil || stationMinutes > 0) &&
				(stationID == nil || input.AssignmentID == nil || *stationID != *input.AssignmentID) {
				fail(w, 422, "exam_session_mismatch", "问诊会话与考站不匹配")
				return
			}
			if _, busy := s.inquiryBusy.LoadOrStore(sessionID, true); busy {
				fail(w, 409, "inquiry_busy", "问诊或评分正在处理，请稍后重试提交")
				return
			}
			defer s.inquiryBusy.Delete(sessionID)
			inquirySession = &sessionID
			var existingID, existingDims, existingSuggestions string
			var existingScore float64
			if err := s.store.DB.QueryRow(ctx(r), "SELECT id,ai_score,dimensions_json,suggestions_json FROM submissions WHERE inquiry_session_id=$1 AND student_id=$2", sessionID, studentID).Scan(&existingID, &existingScore, &existingDims, &existingSuggestions); err == nil {
				var dims, suggestions any
				_ = json.Unmarshal([]byte(existingDims), &dims)
				_ = json.Unmarshal([]byte(existingSuggestions), &suggestions)
				ok(w, map[string]any{"id": existingID, "score": existingScore, "dimensions": dims, "suggestions": suggestions, "provider": "model"})
				return
			}
			if stationID != nil {
				var started string
				var ended time.Time
				err := s.store.DB.QueryRow(ctx(r), `UPDATE inquiry_sessions
					SET exam_handed_at=COALESCE(exam_handed_at,clock_timestamp()),status='ended'
					WHERE id=$1 RETURNING started_at,LEAST(exam_handed_at,exam_expires_at)`, sessionID).
					Scan(&started, &ended)
				start, parseErr := time.Parse(time.RFC3339Nano, started)
				if err != nil || parseErr != nil {
					fail(w, 500, "database_error", "锁定考站答卷失败，请重试交卷")
					return
				}
				input.ElapsedSeconds = max(0, int(ended.Sub(start)/time.Second))
			}
			rows, err := s.store.DB.Query(ctx(r), `SELECT m.id,m.role,m.content,r.question_id,r.reaction_json
				FROM inquiry_messages m LEFT JOIN inquiry_reactions r ON r.reply_id=m.id
				WHERE m.session_id=$1 ORDER BY m.created_at,m.id`, sessionID)
			if err != nil {
				fail(w, 500, "database_error", "读取问诊记录失败")
				return
			}
			messages := []map[string]string{}
			indices := map[string]int{}
			turn := 0
			for rows.Next() {
				var id, role, text string
				var questionID, reactionJSON *string
				if err := rows.Scan(&id, &role, &text, &questionID, &reactionJSON); err != nil {
					rows.Close()
					fail(w, 500, "database_error", "读取问诊记录失败")
					return
				}
				indices[id] = len(messages)
				if role == "patient" || role == "family" {
					turn++
				}
				if questionID != nil && reactionJSON != nil {
					var reaction map[string]any
					index, found := indices[*questionID]
					if found && json.Unmarshal([]byte(*reactionJSON), &reaction) == nil && reaction != nil {
						reaction["turn"] = turn
						reaction["questionIndex"] = index
						reaction["replyIndex"] = len(messages)
						timeline = append(timeline, reaction)
					}
				}
				messages = append(messages, map[string]string{"role": role, "text": text})
			}
			readErr := rows.Err()
			rows.Close()
			if readErr != nil {
				fail(w, 500, "database_error", "读取问诊记录失败")
				return
			}
			if originTurn != nil && turn < *originTurn {
				fail(w, 422, "rehearse", "请先完成重练轮次再提交")
				return
			}
			if len(messages) == 0 && stationID == nil {
				fail(w, 422, "validation_error", "问诊没有可评分的消息")
				return
			}
			blankExam = len(messages) == 0 && stationID != nil
			input.Payload = map[string]any{"session_id": sessionID, "messages": messages}
			if origin != nil {
				input.Payload["origin"] = origin
				input.Payload["originTurn"] = originTurn
			}
		}
	}
	var caseContent, casePatient any
	_ = json.Unmarshal([]byte(content), &caseContent)
	_ = json.Unmarshal([]byte(patient), &casePatient)
	if fields, ok := caseContent.(map[string]any); ok {
		delete(fields, "disclosures")
		delete(fields, "familyFacts")
		if input.Module != "assessment" {
			delete(fields, "exercises")
		}
	}
	if input.Module == "assessment" {
		if !evaluateExercise(caseContent, input.Payload) {
			fail(w, 422, "assessment", "请完成病例模拟评定并填写结果分析")
			return
		}
	}
	rubricRows, err := s.store.DB.Query(ctx(r), "SELECT name,max_score FROM dimensions WHERE module=$1 AND enabled=1 ORDER BY sort_order", input.Module)
	if err != nil {
		fail(w, 500, "database_error", "读取评分量规失败")
		return
	}
	rubric := []map[string]any{}
	for rubricRows.Next() {
		var name string
		var maximum float64
		if rubricRows.Scan(&name, &maximum) == nil {
			rubric = append(rubric, map[string]any{"name": name, "max": maximum})
		}
	}
	rubricRows.Close()
	agentPayload := map[string]any{"module": input.Module, "case": map[string]any{"title": title, "content": caseContent, "patient": casePatient}, "payload": input.Payload, "rubric": rubric}
	if input.Module == "inquiry" {
		delete(input.Payload, "infoPoints")
		delete(input.Payload, "infoPointAnalysis")
		delete(input.Payload, "timeline")
	}
	data := map[string]any{"score": float64(0), "dimensions": []any{}, "suggestions": []string{"本次考站未提交问诊问题。"}, "provider": "empty_exam"}
	if !blankExam {
		result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/evaluate", agentPayload)
		if err != nil {
			log.Printf("submission_agent_failure module=%s error=%v", input.Module, err)
			message := agentUserMessage(err)
			if education != nil {
				message = "宣教评分暂未完成，记录已保留，请重试评分"
			}
			if stationMinutes > 0 {
				message = "答卷已锁定，评分暂未完成，请点击重试评分"
			}
			fail(w, 503, "agent_unavailable", message)
			return
		}
		data, _ = result["data"].(map[string]any)
		if data == nil {
			data = result
		}
	}
	score, validScore := data["score"].(float64)
	if !validScore || math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 100 {
		fail(w, 503, "agent_invalid_response", "评分 Agent 返回了无效结果")
		return
	}
	if input.Module == "inquiry" {
		// Only attach server-recorded reactions after the model has graded the transcript.
		if len(timeline) > 0 {
			input.Payload["timeline"] = timeline
		}
		if patch, valid := coveragePatch(data); valid {
			for key, value := range patch {
				input.Payload[key] = value
			}
		}
	}
	if education != nil {
		input.Payload["transcript"] = education.Transcript
		input.Payload["session_id"] = sessionID
		input.Payload["questions"] = education.Questions
	}
	if stationMinutes == 0 {
		var uses int
		if s.store.DB.QueryRow(ctx(r), "SELECT uses FROM coaching_counts WHERE student_id=$1 AND case_id=$2 AND module=$3", studentID, input.CaseID, input.Module).Scan(&uses) == nil && uses > 0 {
			if input.Payload == nil {
				input.Payload = map[string]any{}
			}
			input.Payload["coachUses"] = uses
		}
	}
	if input.RevisionID != "" {
		if input.Payload == nil {
			input.Payload = map[string]any{}
		}
		input.Payload["revision_of"] = revision.OriginalID
	}
	sid := newID("submission")
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "保存评分失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	if input.RevisionID != "" {
		var completed *string
		var deadline time.Time
		if tx.QueryRow(ctx(r), `SELECT completed_id,deadline FROM revision_requests WHERE id=$1 FOR UPDATE`, input.RevisionID).Scan(&completed, &deadline) != nil {
			fail(w, 500, "database_error", "读取修改状态失败")
			return
		}
		if completed != nil {
			ok(w, map[string]string{"id": *completed})
			return
		}
		if !deadline.After(time.Now()) {
			fail(w, 403, "revision_expired", "已超过重交期限，请联系老师延长")
			return
		}
	}
	var savedDims, savedSuggestions string
	err = tx.QueryRow(ctx(r), `INSERT INTO submissions(id,assignment_id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,elapsed_seconds,status,submitted_at,inquiry_session_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'submitted',$11,$12) ON CONFLICT(inquiry_session_id) DO UPDATE SET inquiry_session_id=EXCLUDED.inquiry_session_id RETURNING id,ai_score,dimensions_json,suggestions_json`, sid, input.AssignmentID, input.CaseID, studentID, input.Module, store.JSON(input.Payload), store.JSON(data["dimensions"]), store.JSON(data["suggestions"]), score, input.ElapsedSeconds, now(), inquirySession).Scan(&sid, &score, &savedDims, &savedSuggestions)
	if err != nil {
		fail(w, 500, "database_error", "保存评分失败，作答记录已保留")
		return
	}
	if education != nil {
		updated, err := tx.Exec(ctx(r), "UPDATE education_sessions SET submission_id=$1 WHERE id=$2 AND version=$3 AND submission_id IS NULL", sid, sessionID, len(education.Transcript))
		if err != nil || updated.RowsAffected() != 1 {
			fail(w, 409, "conflict", "宣教进度已发生变化，请刷新后查看")
			return
		}
	}
	if inquirySession != nil {
		if _, err = tx.Exec(ctx(r), "UPDATE inquiry_sessions SET status='ended',ended_at=$1 WHERE id=$2", now(), *inquirySession); err != nil {
			fail(w, 500, "database_error", "更新问诊状态失败")
			return
		}
	}
	if input.RevisionID != "" {
		_, err = tx.Exec(ctx(r), `UPDATE revision_requests SET completed_id=$2,completed_at=clock_timestamp() WHERE id=$1`, input.RevisionID, sid)
		if err == nil {
			err = notifyUser(ctx(r), tx, revision.TeacherID, "revision_submitted", "学生已提交修改", "请查看原作答与修改后的作答。", "/teacher/revisions", input.RevisionID+".completed")
		}
		if err != nil {
			fail(w, 500, "database_error", "保存修改记录失败")
			return
		}
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存评分失败")
		return
	}
	var dims, suggestions any
	_ = json.Unmarshal([]byte(savedDims), &dims)
	_ = json.Unmarshal([]byte(savedSuggestions), &suggestions)
	ok(w, map[string]any{"id": sid, "score": score, "dimensions": dims, "suggestions": suggestions, "provider": data["provider"]})
}

func (s *Server) submissions(w http.ResponseWriter, r *http.Request, user map[string]any) {
	pageNo, limit := page(r)
	clauses := []string{"(sub.journey_instance_id IS NULL OR $2 OR sub.assignment_id IN(SELECT id FROM assignments WHERE created_by=$1))"}
	args := []any{fmt.Sprint(user["sub"]), auth.Role(user, "admin")}
	if value := r.URL.Query().Get("module"); value != "" {
		args = append(args, value)
		clauses = append(clauses, "sub.module=$"+strconv.Itoa(len(args)))
	}
	if value := r.URL.Query().Get("assignment_id"); value != "" {
		args = append(args, value)
		clauses = append(clauses, "sub.assignment_id=$"+strconv.Itoa(len(args)))
	}
	query := "SELECT sub.id,sub.module,sub.ai_score,sub.teacher_score,sub.elapsed_seconds,sub.submitted_at,st.sid,st.name,c.title FROM submissions sub JOIN students st ON st.id=sub.student_id JOIN cases c ON c.id=sub.case_id WHERE " + strings.Join(clauses, " AND ") + " ORDER BY sub.submitted_at DESC LIMIT $" + strconv.Itoa(len(args)+1) + " OFFSET $" + strconv.Itoa(len(args)+2)
	args = append(args, limit, (pageNo-1)*limit)
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, module, submitted, sid, name, title string
		var ai, teacher *float64
		var elapsed int
		_ = rows.Scan(&id, &module, &ai, &teacher, &elapsed, &submitted, &sid, &name, &title)
		score := ai
		if teacher != nil {
			score = teacher
		}
		result = append(result, map[string]any{"id": id, "module": module, "ai_score": ai, "teacher_score": teacher, "score": score, "elapsed_seconds": elapsed, "submitted_at": submitted, "sid": sid, "student_name": name, "case_title": title})
	}
	ok(w, map[string]any{"items": result, "meta": meta(pageNo, limit, len(result))})
}

func (s *Server) submission(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var journey *string
	if s.store.DB.QueryRow(ctx(r), "SELECT journey_instance_id FROM submissions WHERE id=$1", id(r)).Scan(&journey) == nil && journey != nil {
		if _, _, allowed := s.journeyOwner(r, *journey, user); !allowed {
			fail(w, 404, "not_found", "记录不存在")
			return
		}
	}

	var idValue, module, payload, dimensions, suggestions, submitted string
	var ai, teacher *float64
	var elapsed int
	err := s.store.DB.QueryRow(ctx(r), "SELECT id,module,payload_json,dimensions_json,suggestions_json,ai_score,teacher_score,elapsed_seconds,submitted_at FROM submissions WHERE id=$1", id(r)).Scan(&idValue, &module, &payload, &dimensions, &suggestions, &ai, &teacher, &elapsed, &submitted)
	if err != nil {
		fail(w, 404, "not_found", "提交记录不存在")
		return
	}
	var p, d, g any
	_ = json.Unmarshal([]byte(payload), &p)
	_ = json.Unmarshal([]byte(dimensions), &d)
	_ = json.Unmarshal([]byte(suggestions), &g)
	ok(w, map[string]any{"id": idValue, "module": module, "payload": p, "dimensions": d, "suggestions": g, "ai_score": ai, "teacher_score": teacher, "elapsed_seconds": elapsed, "submitted_at": submitted})
}

func (s *Server) adjustSubmission(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var journey *string
	if s.store.DB.QueryRow(ctx(r), "SELECT journey_instance_id FROM submissions WHERE id=$1", id(r)).Scan(&journey) == nil && journey != nil {
		if _, _, allowed := s.journeyOwner(r, *journey, user); !allowed {
			fail(w, 403, "forbidden", "无权调整此连续实训成绩")
			return
		}
		var archived int
		if s.store.DB.QueryRow(ctx(r), "SELECT se.is_archived FROM journey_instances i JOIN assignments a ON a.id=i.assignment_id JOIN semesters se ON se.id=a.semester_id WHERE i.id=$1", *journey).Scan(&archived) != nil || archived != 0 {
			fail(w, 409, "archived", "归档实训成绩不可修改")
			return
		}
	}

	var input struct {
		Score  *float64 `json:"score"`
		Reason string   `json:"reason"`
	}
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "请求体格式错误")
		return
	}
	if input.Score != nil && (math.IsNaN(*input.Score) || math.IsInf(*input.Score, 0) || *input.Score < 0 || *input.Score > 100) {
		fail(w, 422, "validation_error", "分数必须在0到100之间")
		return
	}
	if input.Score != nil && strings.TrimSpace(input.Reason) == "" {
		fail(w, 422, "reason_required", "教师调分必须填写理由")
		return
	}
	_, err := s.store.DB.Exec(ctx(r), "UPDATE submissions SET teacher_score=$1,adjusted_by=$2,adjusted_at=$3,adjustment_reason=$4 WHERE id=$5", input.Score, fmt.Sprint(user["sub"]), now(), input.Reason, id(r))
	if err != nil {
		fail(w, 404, "not_found", "提交记录不存在")
		return
	}
	ok(w, map[string]any{"id": id(r), "teacher_score": input.Score})
}
