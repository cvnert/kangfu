package httpapi

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strings"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
)

type educationQuestion struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type learnerState struct {
	Emotion struct {
		Mood  string `json:"mood"`
		Level int    `json:"level"`
	} `json:"emotion"`
	Trust         int      `json:"trust"`
	Cooperation   int      `json:"cooperation"`
	Understanding int      `json:"understanding"`
	Statuses      []string `json:"statuses"`
}

type educationTurn struct {
	RequestID string        `json:"request_id"`
	Topic     int           `json:"topic"`
	Role      string        `json:"role"`
	Question  string        `json:"question"`
	Answer    string        `json:"answer"`
	Reply     string        `json:"reply"`
	TeachBack bool          `json:"teachBack"`
	State     *learnerState `json:"state,omitempty"`
}

type educationSession struct {
	ID         string              `json:"id"`
	Goals      []string            `json:"goals,omitempty"`
	Questions  []educationQuestion `json:"questions"`
	Transcript []educationTurn     `json:"transcript"`
	Submission string              `json:"submission,omitempty"`
}

type educationScope struct {
	CaseID     string  `json:"case_id"`
	Assignment *string `json:"assignment_id"`
	Session    string  `json:"session_id"`
}

var questionPrefix = regexp.MustCompile(`^([0-9]+[.、]\s*)?(?:(家属|患者)\s*[:：]\s*)?`)

func educationQuestions(custom string) []educationQuestion {
	result := []educationQuestion{}
	present := map[string]bool{}
	for _, line := range strings.Split(custom, "\n") {
		line = strings.TrimSpace(line)
		prefix := questionPrefix.FindStringSubmatch(line)
		question := strings.TrimSpace(line[len(prefix[0]):])
		if question == "" {
			continue
		}
		role := "patient"
		if prefix[2] == "家属" {
			role = "family"
		}
		present[role] = true
		result = append(result, educationQuestion{role, question})
	}
	if len(result) == 0 {
		choose := func(a, b string) string {
			if rand.IntN(2) == 0 {
				return a
			}
			return b
		}
		return []educationQuestion{
			{"patient", choose("我这次得的是什么病？为什么会影响我的日常活动？", "我的病可能和哪些因素有关？以后要注意些什么？")},
			{"family", choose("回家后我们能帮忙做些什么？", "我们在家协助活动时，怎样避免受伤？")},
			{"patient", choose("通过康复，我能恢复到什么程度？近期先练什么比较合适？", "大概要练多久？如果进步慢，我们该怎么办？")},
			{"family", "训练过程中出现什么情况应该停止，并及时联系医护人员？"},
			{"patient", "回家后用药和复诊要注意什么？感觉好一点能自己停药吗？"},
			{"family", "回家前需要检查家里哪些地方？怎样调整日常活动空间？"},
		}
	}
	if !present["patient"] {
		result = append(result, educationQuestion{"patient", "我自己最需要注意些什么？"})
	}
	if !present["family"] {
		result = append(result, educationQuestion{"family", "作为家属，我能怎样配合？"})
	}
	return result
}

func educationGoals(raw any) []string {
	text, _ := raw.(string)
	goals := []string{}
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		name := strings.TrimSpace(line)
		if name != "" && !seen[name] {
			goals = append(goals, name)
			seen[name] = true
		}
	}
	if len(goals) == 0 {
		return []string{"病情与生活影响", "康复目标与预期", "活动与居家安全", "家庭照护与支持", "复诊与健康管理"}
	}
	return goals
}

func (s *Server) educationCase(w http.ResponseWriter, r *http.Request, scope educationScope, student string) (map[string]any, map[string]any) {
	if scope.Assignment != nil {
		var open bool
		err := s.store.DB.QueryRow(ctx(r), `SELECT EXISTS(SELECT 1 FROM assignments a JOIN assignment_classes ac ON ac.assignment_id=a.id
   JOIN students st ON st.class_id=ac.class_id WHERE st.id=$1 AND a.id=$2 AND a.case_id=$3 AND a.status='ongoing'
   AND a.exam_minutes=0 AND (a.deadline IS NULL OR NULLIF(a.deadline,'')::timestamptz>clock_timestamp()))`, student, *scope.Assignment, scope.CaseID).Scan(&open)
		if key := r.URL.Query().Get("revision_id"); key != "" {
			_, valid := s.activeRevision(r, key, student, scope.CaseID, "education", scope.Assignment)
			open = open || valid
		}
		if err != nil || !open {
			fail(w, 403, "forbidden", "该作业不可进行宣教，请检查分配和截止时间")
			return nil, nil
		}
	}
	var title string
	var patient, content string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT title,patient_json,content_json FROM cases WHERE id=$1 AND status='published'", scope.CaseID).Scan(&title, &patient, &content); err != nil {
		fail(w, 404, "not_found", "病例不存在或尚未发布")
		return nil, nil
	}
	fields := map[string]any{}
	_ = json.Unmarshal([]byte(content), &fields)
	return map[string]any{"title": title, "patient": json.RawMessage(patient), "content": fields}, fields
}

func (s *Server) readEducation(w http.ResponseWriter, r *http.Request, scope educationScope, student string) *educationSession {
	var raw, submission string
	var session educationSession
	err := s.store.DB.QueryRow(ctx(r), `SELECT state_json,COALESCE(submission_id,'') FROM education_sessions
  WHERE id=$1 AND student_id=$2 AND case_id=$3 AND assignment_id IS NOT DISTINCT FROM $4`, scope.Session, student, scope.CaseID, scope.Assignment).Scan(&raw, &submission)
	if err != nil || json.Unmarshal([]byte(raw), &session) != nil {
		fail(w, 404, "not_found", "未找到对应的宣教记录")
		return nil
	}
	session.Submission = submission
	return &session
}

func (session *educationSession) respond(w http.ResponseWriter, independent bool) {
	if independent {
		session.Goals = nil
		for i := range session.Transcript {
			session.Transcript[i].State = nil
		}
	}
	ok(w, session)
}

func (s *Server) educationSession(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var scope educationScope
	if body(r, &scope) != nil || scope.CaseID == "" {
		fail(w, 422, "validation_error", "请选择宣教病例")
		return
	}
	student := auth.StudentID(user)
	scenario, fields := s.educationCase(w, r, scope, student)
	if scenario == nil {
		return
	}
	if scope.Session != "" {
		if session := s.readEducation(w, r, scope, student); session != nil {
			session.respond(w, fields["coachMode"] == "independent")
		}
		return
	}
	custom, _ := fields["educationQuestions"].(string)
	session := educationSession{ID: newID("education"), Questions: educationQuestions(custom), Goals: educationGoals(fields["educationGoals"]), Transcript: []educationTurn{}}
	if len(session.Goals) > 12 {
		fail(w, 422, "validation_error", "请联系教师将宣教目标调整至 12 项以内")
		return
	}
	_, err := s.store.DB.Exec(ctx(r), `INSERT INTO education_sessions(id,student_id,case_id,assignment_id,state_json,started_at) VALUES($1,$2,$3,$4,$5,$6)`, session.ID, student, scope.CaseID, scope.Assignment, store.JSON(session), now())
	if err != nil {
		fail(w, 500, "database_error", "无法创建宣教会话")
		return
	}
	session.respond(w, fields["coachMode"] == "independent")
}

func (state learnerState) valid(n int) bool {
	if len(state.Statuses) != n || state.Emotion.Mood == "" || state.Emotion.Level < -1 || state.Emotion.Level > 3 {
		return false
	}
	for _, value := range []int{state.Trust, state.Cooperation, state.Understanding} {
		if value < 1 || value > 5 {
			return false
		}
	}
	for _, status := range state.Statuses {
		switch status {
		case "untouched", "explained", "misunderstood", "confirmed":
		default:
			return false
		}
	}
	return true
}

func (s *Server) educationMessage(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		educationScope
		RequestID string `json:"request_id"`
		Topic     int    `json:"topic"`
		Version   int    `json:"version"`
		Message   string `json:"message"`
	}
	if body(r, &input) != nil || !inquiryRequestID.MatchString(input.RequestID) || input.Session == "" || strings.TrimSpace(input.Message) == "" || len([]rune(input.Message)) > 4000 {
		fail(w, 422, "validation_error", "请填写 1 到 4000 字的宣教内容并选择话题")
		return
	}
	if _, busy := s.educationBusy.LoadOrStore(input.Session, true); busy {
		fail(w, 409, "busy", "上一轮宣教仍在处理，请稍后重试")
		return
	}
	defer s.educationBusy.Delete(input.Session)
	student := auth.StudentID(user)
	scenario, fields := s.educationCase(w, r, input.educationScope, student)
	if scenario == nil {
		return
	}
	session := s.readEducation(w, r, input.educationScope, student)
	if session == nil {
		return
	}
	if input.Topic < 0 || input.Topic >= len(session.Questions) || session.Submission != "" {
		fail(w, 409, "invalid_topic", "话题无效或宣教已提交，请刷新")
		return
	}
	prompt := session.Questions[input.Topic]
	turn := educationTurn{RequestID: input.RequestID, Topic: input.Topic, Role: prompt.Role, Question: prompt.Text, Answer: strings.TrimSpace(input.Message)}
	var state any = map[string]any{}
	history := []map[string]string{}
	for i, t := range session.Transcript {
		if t.RequestID == input.RequestID {
			if i != input.Version || t.Topic != turn.Topic || t.Answer != turn.Answer {
				fail(w, 409, "conflict", "消息已变更，请刷新后继续")
				return
			}
			session.respond(w, fields["coachMode"] == "independent")
			return
		}
		if t.Role != prompt.Role {
			continue
		}
		if t.Topic == input.Topic {
			turn.Question = t.Reply
		}
		state = t.State
		history = append(history, map[string]string{"question": t.Question, "answer": t.Answer, "reply": t.Reply})
	}
	if input.Version != len(session.Transcript) {
		fail(w, 409, "conflict", "宣教进度已更新，请刷新后继续")
		return
	}
	if len(history) > 16 {
		history = history[len(history)-16:]
	}
	independent := fields["coachMode"] == "independent"
	removeTeacherNotes(fields)
	for _, key := range []string{"disclosures", "familyFacts", "exercises", "educationQuestions", "coachMode"} {
		delete(fields, key)
	}
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/education", map[string]any{"role": turn.Role, "question": turn.Question, "message": turn.Answer, "state": state, "goals": session.Goals, "history": history, "case": scenario})
	if err != nil {
		fail(w, 503, "unavailable", "暂时无法获得宣教回复，内容已保留，请重试")
		return
	}
	var response struct {
		State     learnerState `json:"state"`
		Reply     string       `json:"reply"`
		TeachBack *bool        `json:"teachBack"`
	}
	if json.Unmarshal([]byte(store.JSON(result["data"])), &response) != nil || !response.State.valid(len(session.Goals)) || response.TeachBack == nil || strings.TrimSpace(response.Reply) == "" {
		fail(w, 503, "invalid_response", "宣教回复不完整，请重试")
		return
	}
	turn.Reply = response.Reply
	turn.State = &response.State
	turn.TeachBack = *response.TeachBack
	session.Transcript = append(session.Transcript, turn)
	saved, err := s.store.DB.Exec(ctx(r), `UPDATE education_sessions SET state_json=$1,version=version+1 WHERE id=$2 AND version=$3 AND submission_id IS NULL`, store.JSON(session), input.Session, input.Version)
	if err != nil || saved.RowsAffected() != 1 {
		fail(w, 409, "conflict", "未保存本轮，请刷新后重试")
		return
	}
	session.respond(w, independent)
}
