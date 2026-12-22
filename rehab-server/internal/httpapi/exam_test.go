package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestExamDeadlineUsesEarlierOfDurationAndAssignmentDeadline(t *testing.T) {
	start := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	deadline := start.Add(3 * time.Minute).Format(time.RFC3339)
	if got := examDeadline(start, 10, &deadline); !got.Equal(start.Add(3 * time.Minute)) {
		t.Fatalf("assignment cutoff must cap the timer: %v", got)
	}
	if got := examDeadline(start, 10, nil); !got.Equal(start.Add(10 * time.Minute)) {
		t.Fatalf("expected ten minutes from entry: %v", got)
	}
}

func TestExamStationLifecycle(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL test database")
	}
	ctx := context.Background()
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := db.Init(ctx); err != nil {
		t.Fatal(err)
	}
	var studentID, classID, semesterID, caseID string
	if err := db.DB.QueryRow(ctx, "SELECT id,class_id,semester_id FROM students WHERE status='active' LIMIT 1").Scan(&studentID, &classID, &semesterID); err != nil {
		t.Fatal(err)
	}
	if err := db.DB.QueryRow(ctx, "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	var scoringCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/agent/inquiry/respond":
			ok(w, map[string]any{"reply": "我自己穿衣有点困难。", "guidance": map[string]any{"feedback": "隐藏提示", "trust": 4}, "memory": map[string]any{}, "reaction": map[string]any{"mood": "平静", "trust": 4, "cooperation": 3}})
		case "/v1/agent/evaluate":
			var body struct{ Payload map[string]any }
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Payload["timeline"] != nil {
				t.Error("timeline should not be sent for grading")
			}
			if scoringCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			ok(w, map[string]any{"score": 78, "dimensions": []any{}, "suggestions": []string{"练习确认信息"}})
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()
	secret := "exam-test"
	server := New(config.Config{AgentURL: upstream.URL, TokenSecret: secret}, db).Handler()
	student := auth.IssueToken(secret, auth.User{Role: "student", StudentID: &studentID}, time.Hour)
	teacher := auth.IssueToken(secret, auth.User{ID: "exam-test-teacher", Role: "teacher"}, time.Hour)
	call := func(method, path, token string, body any, expected int) map[string]any {
		t.Helper()
		content, _ := json.Marshal(body)
		request := httptest.NewRequest(method, path, bytes.NewReader(content))
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != expected {
			t.Fatalf("%s %s returned %d instead of %d: %s", method, path, response.Code, expected, response.Body)
		}
		var envelope struct{ Data map[string]any }
		_ = json.Unmarshal(response.Body.Bytes(), &envelope)
		return envelope.Data
	}
	created := call("POST", "/v1/teacher/assignments", teacher, map[string]any{
		"title": newID("exam_test"), "case_id": caseID, "semester_id": semesterID,
		"class_ids": []string{classID}, "exam_minutes": 5,
	}, 200)
	assignmentID := created["id"].(string)
	t.Cleanup(func() {
		for _, query := range []string{"DELETE FROM submissions WHERE assignment_id=$1", "DELETE FROM inquiry_sessions WHERE exam_assignment_id=$1", "DELETE FROM assignments WHERE id=$1"} {
			if _, err := db.DB.Exec(ctx, query, assignmentID); err != nil {
				t.Error(err)
			}
		}
	})
	path := "/v1/student/assignments/" + assignmentID + "/exam-attempt"
	if ready := call("GET", path, student, nil, 200); ready["state"] != "ready" {
		t.Fatalf("viewing an exam must not start its timer: %v", ready)
	}
	started := call("POST", path, student, nil, 200)
	sessionID := started["session_id"].(string)
	startedAgain := call("POST", path, student, nil, 200)
	if startedAgain["session_id"] != sessionID || startedAgain["expires_at"] != started["expires_at"] {
		t.Fatal("reentering changed the exam session or deadline")
	}
	message := map[string]any{"case_id": caseID, "session_id": sessionID, "message": "您穿衣需要帮助吗？", "request_id": "exam_request_1"}
	reply := call("POST", "/v1/student/inquiry/messages", student, message, 200)
	history := call("GET", "/v1/student/inquiry/sessions/"+sessionID, student, nil, 200)
	if reply["guidance"] != nil || history["guidance"] != nil || reply["reaction"] != nil || history["timeline"] != nil {
		t.Fatal("exam responses must not disclose coaching")
	}
	if _, err := db.DB.Exec(ctx, "UPDATE inquiry_sessions SET exam_expires_at=clock_timestamp()-interval '1 second' WHERE id=$1", sessionID); err != nil {
		t.Fatal(err)
	}
	message["request_id"] = "exam_request_2"
	call("POST", "/v1/student/inquiry/messages", student, message, 409)
	submission := map[string]any{"case_id": caseID, "assignment_id": assignmentID, "module": "assessment", "payload": map[string]any{"session_id": sessionID}}
	call("POST", "/v1/submissions", student, submission, 422)
	submission["module"] = "inquiry"
	submission["assignment_id"] = nil
	call("POST", "/v1/submissions", student, submission, 422)
	submission["assignment_id"] = assignmentID
	call("POST", "/v1/submissions", student, submission, 503)
	if state := call("GET", path, student, nil, 200)["state"]; state != "handed" {
		t.Fatalf("failed scoring must preserve the handed-in state: %v", state)
	}
	result := call("POST", "/v1/submissions", student, submission, 200)
	duplicate := call("POST", "/v1/submissions", student, submission, 200)
	if result["score"] != float64(78) || result["id"] != duplicate["id"] || scoringCalls.Load() != 2 {
		t.Fatalf("expected one saved grade after one retry: %v, %v", result, duplicate)
	}
	saved := call("GET", path, student, nil, 200)
	if saved["state"] != "submitted" || saved["submission_id"] != result["id"] {
		t.Fatalf("could not restore the completed exam: %v", saved)
	}
	teacherResult := call("GET", "/v1/teacher/submissions/"+result["id"].(string), teacher, nil, 200)
	payload := teacherResult["payload"].(map[string]any)
	turns, ok := payload["timeline"].([]any)
	if !ok || len(turns) != 1 {
		t.Fatalf("missing or duplicated exam reaction: %v", turns)
	}
	turn := turns[0].(map[string]any)
	if turn["trust"] != float64(4) || turn["questionIndex"] != float64(0) || turn["replyIndex"] != float64(1) {
		t.Fatalf("wrong timeline references: %v", turn)
	}
	if teacherResult["ai_score"] != float64(78) {
		t.Fatalf("teacher must see the exam score: %v", teacherResult)
	}
}
