package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestCoverageRequiresTeacherAuthentication(t *testing.T) {
	s := New(config.Config{TokenSecret: "coverage-test-secret"}, nil)
	request := func(token string) int {
		r := httptest.NewRequest(http.MethodPost, "/v1/teacher/submissions/test/coverage", nil)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w.Code
	}
	if got := request(""); got != 401 {
		t.Fatalf("unauthenticated: got %d", got)
	}
	student := auth.IssueToken("coverage-test-secret", auth.User{ID: "test", Role: "student"}, time.Hour)
	if got := request(student); got != 403 {
		t.Fatalf("student: got %d", got)
	}
	s.coverageLocks.Store("test", true)
	teacher := auth.IssueToken("coverage-test-secret", auth.User{ID: "teacher", Role: "teacher"}, time.Hour)
	if got := request(teacher); got != 429 {
		t.Fatalf("concurrent duplicate: got %d", got)
	}
}

func TestCoveragePersistsIndependentlyOfGradesAndCachesHistoryAnalysis(t *testing.T) {
	url := os.Getenv("REHAB_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal("cannot open integration database")
	}
	defer db.Close()
	var studentID, caseID string
	if err = db.DB.QueryRow(context.Background(), "SELECT id FROM students LIMIT 1").Scan(&studentID); err != nil {
		t.Fatal(err)
	}
	if err = db.DB.QueryRow(context.Background(), "SELECT id FROM cases LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	sid := newID("test_coverage")
	original := `{"messages":[{"role":"user","text":"您之前有高血压吗？"},{"role":"patient","text":"我有八年高血压"}]}`
	_, err = db.DB.Exec(context.Background(), "INSERT INTO submissions(id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,teacher_score,elapsed_seconds,submitted_at,adjustment_reason) VALUES($1,$2,$3,'inquiry',$4,'[]','[]',40,55,300,$5,'保留调分')", sid, caseID, studentID, original, now())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.DB.Exec(context.Background(), "DELETE FROM submissions WHERE id=$1", sid) }()
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var input struct {
			Payload map[string]any `json:"payload"`
		}
		_ = json.NewDecoder(r.Body).Decode(&input)
		if !strings.Contains(store.JSON(input.Payload), "高血压") {
			t.Error("must analyze saved transcript")
		}
		if calls == 1 {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"detail":"模型生成超时"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"infoPoints":[{"id":"past","name":"既往病史","hit":true,"status":"covered","messageIndex":0,"evidence":"您之前有高血压吗？","reason":"已询问"}],"coverage_version":1,"provider":"model"}}`))
	}))
	defer upstream.Close()
	s := New(config.Config{AgentURL: upstream.URL, TokenSecret: "coverage-test-secret"}, db)
	token := auth.IssueToken("coverage-test-secret", auth.User{ID: "teacher-test", Role: "teacher"}, time.Hour)
	post := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/v1/teacher/submissions/"+sid+"/coverage", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	if got := post(); got.Code != 503 {
		t.Fatalf("agent failure: %s", got.Body.String())
	}
	var afterFailure string
	_ = db.DB.QueryRow(context.Background(), "SELECT payload_json FROM submissions WHERE id=$1", sid).Scan(&afterFailure)
	if afterFailure != original {
		t.Fatal("failed analysis modified saved payload")
	}
	if got := post(); got.Code != 200 {
		t.Fatalf("analysis: %s", got.Body.String())
	}
	if got := post(); got.Code != 200 || calls != 2 {
		t.Fatalf("cached analysis must not call model again: %s", got.Body.String())
	}
	var payload, reason string
	var ai, teacher float64
	_ = db.DB.QueryRow(context.Background(), "SELECT payload_json,ai_score,teacher_score,adjustment_reason FROM submissions WHERE id=$1", sid).Scan(&payload, &ai, &teacher, &reason)
	if ai != 40 || teacher != 55 || reason != "保留调分" {
		t.Fatal("coverage must not modify grades")
	}
	if !strings.Contains(payload, "infoPoints") || !strings.Contains(payload, "我有八年高血压") {
		t.Fatal("coverage and raw dialogue must both persist")
	}
}
