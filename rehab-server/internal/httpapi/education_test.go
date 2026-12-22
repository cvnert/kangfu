package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestEducationQuestions(t *testing.T) {
	items := educationQuestions("患者：第一题？\r\n\n2. 家属: 第二题？\n第三题？")
	if len(items) != 3 || items[0].Text != "第一题？" || items[1].Role != "family" || items[1].Text != "第二题？" || items[2].Role != "patient" {
		t.Fatal(items)
	}
	if len(educationQuestions("   ")) != 6 || educationQuestions("患者：单题")[1].Role != "family" {
		t.Fatal("missing role fallback")
	}
	if goals := educationGoals(" 目标甲\n 目标乙\n目标甲"); len(goals) != 2 || goals[0] != "目标甲" {
		t.Fatal(goals)
	}
}

func TestIndependentEducationHidesFeedback(t *testing.T) {
	session := educationSession{Goals: []string{"课后反馈"}, Transcript: []educationTurn{{Reply: "模拟反馈", State: &learnerState{Trust: 5}}}}
	w := httptest.NewRecorder()
	session.respond(w, true)
	if strings.Contains(w.Body.String(), "课后反馈") || strings.Contains(w.Body.String(), "trust") || !strings.Contains(w.Body.String(), "模拟反馈") {
		t.Fatal(w.Body)
	}
}

func TestEducationSessionAndCanonicalScoring(t *testing.T) {
	url := os.Getenv("REHAB_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL for integration tests")
	}
	c := context.Background()
	db, err := store.Open(c, url)
	if err != nil {
		t.Fatal("cannot open integration database")
	}
	defer db.Close()
	var student, cid string
	if err = db.DB.QueryRow(c, "SELECT id FROM students ORDER BY created_at LIMIT 1").Scan(&student); err != nil {
		t.Fatal(err)
	}
	cid = newID("test_education_case")
	err = db.DB.QueryRow(c, `INSERT INTO cases(id,title,rehab_type_id,disease_id,difficulty,source,status,patient_json,content_json,tags_json,created_by,created_at,updated_at)
 SELECT $1,'宣教测试',rehab_type_id,disease_id,difficulty,source,status,patient_json,'{"coachMode":"independent","educationGoals":"教学目标","educationQuestions":"患者：问题一？\n家属：问题二？"}',tags_json,created_by,created_at,updated_at FROM cases WHERE status='published' LIMIT 1 RETURNING id`, cid).Scan(&cid)
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Exec(c, "DELETE FROM cases WHERE id=$1", cid)
	messages, scores := 0, 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if r.URL.Path == "/v1/agent/evaluate" {
			scores++
			raw := store.JSON(payload["payload"])
			if strings.Contains(raw, "fake") || strings.Contains(raw, "trust") || !strings.Contains(raw, "学生原话") {
				t.Error("unexpected score input", raw)
			}
			if scores == 1 {
				w.WriteHeader(503)
				return
			}
			ok(w, map[string]any{"score": 50, "suggestions": []string{"复盘"}, "dimensions": []any{}})
			return
		}
		messages++
		if messages == 1 {
			w.WriteHeader(503)
			return
		}
		if payload["role"] == "family" && (len(payload["history"].([]any)) != 0 || store.JSON(payload["state"]) != "{}") {
			t.Error("mixed learner histories")
		}
		statuses := make([]string, len(payload["goals"].([]any)))
		for i := range statuses {
			statuses[i] = "explained"
		}
		ok(w, map[string]any{"reply": "我明白了", "teachBack": false, "state": map[string]any{"emotion": map[string]any{"mood": "平静", "level": 0}, "trust": 3, "cooperation": 3, "understanding": 2, "statuses": statuses}})
	}))
	defer upstream.Close()
	s := New(config.Config{AgentURL: upstream.URL}, db)
	user := map[string]any{"student_id": student}
	post := func(handler func(http.ResponseWriter, *http.Request, map[string]any), payload any, status int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(store.JSON(payload))), user)
		if w.Code != status {
			t.Fatalf("expected %d got %d %s", status, w.Code, w.Body)
		}
		var result struct {
			Data map[string]any `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &result)
		return result.Data
	}
	scope := map[string]any{"case_id": cid}
	start := post(s.educationSession, scope, 200)
	id := start["id"]
	defer func() {
		_, _ = db.DB.Exec(c, "DELETE FROM submissions WHERE id=(SELECT submission_id FROM education_sessions WHERE id=$1)", id)
		_, _ = db.DB.Exec(c, "DELETE FROM education_sessions WHERE id=$1", id)
	}()
	scope["session_id"] = id
	user["student_id"] = "another_fixture"
	post(s.educationSession, scope, 404)
	user["student_id"] = student
	topics := map[string]int{}
	for i, q := range start["questions"].([]any) {
		topics[q.(map[string]any)["role"].(string)] = i
	}
	req := map[string]any{"case_id": cid, "session_id": id, "message": "学生原话", "request_id": "turn_patient", "topic": topics["patient"], "version": 0}
	post(s.educationMessage, req, 503)
	for _, result := range []map[string]any{post(s.educationMessage, req, 200), post(s.educationMessage, req, 200), post(s.educationSession, scope, 200)} {
		if result["goals"] != nil || strings.Contains(store.JSON(result), "trust") {
			t.Fatal("independent feedback visible before grading")
		}
	}
	req["message"] = "改过的消息"
	post(s.educationMessage, req, 409)
	req["topic"], req["request_id"] = topics["family"], "turn_family"
	post(s.educationMessage, req, 409)
	req["version"] = 1
	post(s.educationMessage, req, 200)
	if messages != 3 {
		t.Fatal(messages)
	}
	payload := map[string]any{"session_id": id, "transcript": "fake", "version": 1}
	grade := map[string]any{"case_id": cid, "module": "education", "payload": payload}
	post(s.createSubmission, grade, 409)
	payload["version"] = 2
	post(s.createSubmission, grade, 503)
	result := post(s.createSubmission, grade, 200)
	if post(s.createSubmission, grade, 200)["id"] != result["id"] || scores != 2 {
		t.Fatal("duplicate submission")
	}
	post(s.educationMessage, req, 409)
	var saved string
	if db.DB.QueryRow(c, "SELECT payload_json FROM submissions WHERE id=$1", result["id"]).Scan(&saved) != nil || !strings.Contains(saved, "trust") || strings.Contains(saved, "fake") {
		t.Fatal("missing final state")
	}
}
