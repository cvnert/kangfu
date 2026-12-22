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

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

// Opt-in PostgreSQL regression test. Only its uniquely named fixture rows are removed.
func TestSubmissionFailureRetryAndCanonicalHistory(t *testing.T) {
	url := os.Getenv("REHAB_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal("cannot open integration database")
	}
	t.Cleanup(db.Close)
	var studentID, caseID string
	if err = db.DB.QueryRow(context.Background(), "SELECT id FROM students ORDER BY created_at LIMIT 1").Scan(&studentID); err != nil {
		t.Fatal(err)
	}
	if err = db.DB.QueryRow(context.Background(), "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	sessionID := newID("test_inquiry")
	_, err = db.DB.Exec(context.Background(), "INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at) VALUES($1,$2,$3,'active',$4)", sessionID, caseID, studentID, now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.DB.Exec(context.Background(), "DELETE FROM submissions WHERE inquiry_session_id=$1", sessionID); err != nil {
			t.Error("fixture submission cleanup failed")
		}
		if _, err := db.DB.Exec(context.Background(), "DELETE FROM inquiry_sessions WHERE id=$1", sessionID); err != nil {
			t.Error("fixture session cleanup failed")
		}
	})
	_, err = db.DB.Exec(context.Background(), "INSERT INTO inquiry_messages VALUES($1,$2,'user','persisted transcript',$3)", newID("test_msg"), sessionID, now())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var input map[string]any
		_ = json.NewDecoder(r.Body).Decode(&input)
		data, _ := json.Marshal(input["payload"])
		if strings.Contains(string(data), "client forged transcript") || !strings.Contains(string(data), "persisted transcript") {
			t.Error("scorer must receive database transcript")
		}
		if calls == 1 {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"detail":"模型生成超时，记录已保留"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"score":0,"dimensions":[],"suggestions":["test"],"infoPoints":[{"id":"chief","name":"起病经过","hit":true,"status":"covered","messageIndex":0,"evidence":"persisted transcript"}],"coverage_version":1,"provider":"model"}}`))
	}))
	defer upstream.Close()
	s := New(config.Config{AgentURL: upstream.URL}, db)
	user := map[string]any{"student_id": studentID}
	if auth.StudentID(user) != studentID {
		t.Fatal("invalid fixture user")
	}
	post := func() *httptest.ResponseRecorder {
		payload := map[string]any{"case_id": caseID, "module": "inquiry", "payload": map[string]any{"session_id": sessionID, "messages": "client forged transcript"}}
		data, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		s.createSubmission(w, httptest.NewRequest(http.MethodPost, "/v1/submissions", bytes.NewReader(data)), user)
		return w
	}
	state := func() string {
		var status string
		if err := db.DB.QueryRow(context.Background(), "SELECT status FROM inquiry_sessions WHERE id=$1", sessionID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		return status
	}
	failed := post()
	if failed.Code != 503 || !strings.Contains(failed.Body.String(), "模型生成超时") || state() != "active" {
		t.Fatalf("failure must retain active session: %s", failed.Body.String())
	}
	saved := post()
	if saved.Code != 200 || state() != "ended" {
		t.Fatalf("retry must save zero score: %s", saved.Body.String())
	}
	var savedPayload string
	if err := db.DB.QueryRow(context.Background(), "SELECT payload_json FROM submissions WHERE inquiry_session_id=$1", sessionID).Scan(&savedPayload); err != nil || !strings.Contains(savedPayload, "infoPointAnalysis") || !strings.Contains(savedPayload, "infoPoints") {
		t.Fatal("new inquiry submission must persist model coverage alongside the canonical transcript")
	}
	retry := post()
	if retry.Code != 200 || calls != 2 || retry.Body.String() != saved.Body.String() {
		t.Fatalf("duplicate retry must return original submission without scoring again: %s", retry.Body.String())
	}
}
