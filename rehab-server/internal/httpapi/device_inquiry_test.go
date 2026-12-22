package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestDeviceInquirySessionAndRetry(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL test database")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := db.Init(context.Background()); err != nil {
		t.Fatal(err)
	}
	var student, caseID string
	if err := db.DB.QueryRow(context.Background(), "SELECT id FROM students LIMIT 1").Scan(&student); err != nil {
		t.Fatal(err)
	}
	if err := db.DB.QueryRow(context.Background(), "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	calls, failing := 0, false
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var input struct {
			Message string              `json:"message"`
			History []map[string]string `json:"history"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		for _, message := range input.History {
			if message["text"] == input.Message {
				t.Error("current question duplicated in prior history")
			}
		}
		if failing {
			w.WriteHeader(503)
			return
		}
		ok(w, map[string]any{"reply": "我现在用左手喝水。", "guidance": map[string]any{}, "memory": map[string]any{}, "provider": "test"})
	}))
	defer agent.Close()
	server := New(config.Config{AgentURL: agent.URL}, db)
	user := map[string]any{"student_id": student}
	call := func(handler func(http.ResponseWriter, *http.Request, map[string]any), input any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(input)
		out := httptest.NewRecorder()
		handler(out, httptest.NewRequest("POST", "/", bytes.NewReader(raw)), user)
		return out
	}
	started := call(server.startInquiry, map[string]any{"case_id": caseID})
	if started.Code != 200 {
		t.Fatalf("start: %s", started.Body.String())
	}
	var start struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(started.Body.Bytes(), &start); err != nil || start.Data.ID == "" {
		t.Fatal("missing persisted session")
	}
	sid := start.Data.ID
	t.Cleanup(func() {
		_, err := db.DB.Exec(context.Background(), "DELETE FROM inquiry_sessions WHERE id=$1", sid)
		if err != nil {
			t.Error(err)
		}
	})
	msg := map[string]any{"case_id": caseID, "session_id": sid, "request_id": "device_request_001", "message": "您现在怎么喝水？"}
	first := call(server.inquiryMessage, msg)
	if first.Code != 200 {
		t.Fatalf("first: %s", first.Body.String())
	}
	second := call(server.inquiryMessage, msg)
	if second.Code != 200 || calls != 1 {
		t.Fatalf("duplicate must reuse reply, status=%d calls=%d", second.Code, calls)
	}
	msg["message"] = "different text"
	if call(server.inquiryMessage, msg).Code != 409 {
		t.Fatal("same request ID cannot change its question")
	}
	msg["request_id"] = "device_request_002"
	failing = true
	if call(server.inquiryMessage, msg).Code != 503 {
		t.Fatal("must report actual Agent failure")
	}
	if _, err := db.DB.Exec(context.Background(), "INSERT INTO inquiry_messages VALUES($1,$2,'patient','intervening saved reply',$3)", sid+"_interleaved", sid, now()); err != nil {
		t.Fatal(err)
	}
	failing = false
	if call(server.inquiryMessage, msg).Code != 200 {
		t.Fatal("retry must succeed")
	}
	if _, err := db.DB.Exec(context.Background(), "DELETE FROM inquiry_messages WHERE id=$1", sid+"_interleaved"); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.DB.QueryRow(context.Background(), "SELECT count(*) FROM inquiry_messages WHERE session_id=$1", sid).Scan(&count); err != nil || count != 4 {
		t.Fatalf("expected two pairs, got %d: %v", count, err)
	}
	_, err = db.DB.Exec(context.Background(), "UPDATE inquiry_sessions SET status='ended' WHERE id=$1", sid)
	if err != nil {
		t.Fatal(err)
	}
	msg["request_id"] = "device_request_003"
	if call(server.inquiryMessage, msg).Code != 409 {
		t.Fatal("closed session must not accept new messages")
	}
	user["student_id"] = "unrelated_student"
	if call(server.inquiryMessage, msg).Code != 404 {
		t.Fatal("must enforce ownership")
	}
}
