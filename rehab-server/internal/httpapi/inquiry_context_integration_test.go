package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestInquiryRetainsFullHistoryAndPersistsDerivedMemory(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL for PostgreSQL integration")
	}
	ctx := context.Background()
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal("cannot open integration database")
	}
	t.Cleanup(db.Close)
	var studentID, caseID string
	if err = db.DB.QueryRow(ctx, "SELECT id FROM students LIMIT 1").Scan(&studentID); err != nil {
		t.Fatal(err)
	}
	if err = db.DB.QueryRow(ctx, "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	sessionID := newID("test_context")
	if _, err = db.DB.Exec(ctx, "INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at) VALUES($1,$2,$3,'active',$4)", sessionID, caseID, studentID, now()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.DB.Exec(ctx, "DELETE FROM inquiry_sessions WHERE id=$1", sessionID); err != nil {
			t.Error("fixture cleanup failed")
		}
	})
	for i := 0; i < 70; i++ {
		role := "user"
		if i%2 == 1 {
			role = "patient"
		}
		if _, err = db.DB.Exec(ctx, "INSERT INTO inquiry_messages VALUES($1,$2,$3,$4,$5)", fmt.Sprintf("%s_%03d", sessionID, i), sessionID, role, fmt.Sprintf("original message %d", i), fmt.Sprintf("2026-01-01T00:%02d:%02dZ", i/60, i%60)); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var input struct {
			History []map[string]string `json:"history"`
			Memory  map[string]any      `json:"memory"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if len(input.History) < 70 || input.History[0]["text"] != "original message 0" {
			t.Error("Go must not silently truncate the original history")
		}
		if calls == 2 && input.Memory["through"] != float64(60) {
			t.Error("saved derived memory must be reused on the next request")
		}
		_, _ = w.Write([]byte(`{"data":{"reply":"test patient reply","provider":"deepseek","guidance":{"feedback":"test","next_questions":[],"missing_case_data":[]},"memory":{"version":1,"through":60,"summary":{"patient_facts":["retained early fact"]}}}}`))
	}))
	defer agent.Close()
	s := New(config.Config{AgentURL: agent.URL}, db)
	for i := 0; i < 2; i++ {
		input, _ := json.Marshal(map[string]any{"case_id": caseID, "session_id": sessionID, "message": "next question"})
		w := httptest.NewRecorder()
		s.inquiryMessage(w, httptest.NewRequest(http.MethodPost, "/v1/student/inquiry/messages", bytes.NewReader(input)), map[string]any{"student_id": studentID})
		if w.Code != 200 {
			t.Fatalf("inquiry failed: %s", w.Body.String())
		}
	}
	var count int
	if err = db.DB.QueryRow(ctx, "SELECT COUNT(*) FROM inquiry_messages WHERE session_id=$1", sessionID).Scan(&count); err != nil || count != 74 {
		t.Fatal("raw transcript must remain intact after context compaction")
	}
}
