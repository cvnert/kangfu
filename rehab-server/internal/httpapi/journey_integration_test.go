package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The fake upstream exercises database/API boundaries. Python tests exercise the
// real transition engine; the browser smoke test connects both real services.
func TestJourneyIntegration(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL to a dedicated database")
	}
	if strings.Contains(dsn, "?") {
		dsn += "&pool_max_conns=1"
	} else {
		dsn += "?pool_max_conns=1"
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := context.Background()
	prefix := newID("journey_qa")
	caseID := prefix + "case"
	classID := prefix + "class"
	s1 := prefix + "s1"
	s2 := prefix + "s2"
	u1 := prefix + "u1"
	u2 := prefix + "u2"
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.DB.Exec(c, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO cases SELECT $1,title,rehab_type_id,disease_id,difficulty,source,status,patient_json,content_json,tags_json,created_by,created_at,updated_at FROM cases WHERE id='case_demo'`, caseID)
	exec(`INSERT INTO classes(id,name,semester_id,created_at) VALUES($1,'Journey QA','sem_demo',$2)`, classID, now())
	for i, pair := range [][2]string{{s1, u1}, {s2, u2}} {
		exec(`INSERT INTO students(id,sid,name,class_id,semester_id,password_hash,created_at) VALUES($1,$1,$2,$3,'sem_demo','unused',$4)`, pair[0], fmt.Sprint("QA", i), classID, now())
		exec(`INSERT INTO users(id,username,password_hash,role,display_name,student_id,created_at) VALUES($1,$1,'unused','student','QA',$2,$3)`, pair[1], pair[0], now())
	}
	defer func() {
		exec(`DELETE FROM audit_logs WHERE resource_id IN(SELECT id FROM journey_instances WHERE assignment_id IN(SELECT id FROM assignments WHERE case_id=$1))`, caseID)
		exec(`DELETE FROM notifications WHERE recipient_id=ANY($1)`, []string{u1, u2})
		exec(`DELETE FROM submissions WHERE case_id=$1`, caseID)
		exec(`DELETE FROM journey_instances WHERE assignment_id IN(SELECT id FROM assignments WHERE case_id=$1)`, caseID)
		exec(`DELETE FROM assignments WHERE case_id=$1`, caseID)
		exec(`DELETE FROM journey_versions WHERE case_id=$1`, caseID)
		exec(`DELETE FROM cases WHERE id=$1`, caseID)
		exec(`DELETE FROM users WHERE id=ANY($1)`, []string{u1, u2})
		exec(`DELETE FROM students WHERE id=ANY($1)`, []string{s1, s2})
		exec(`DELETE FROM classes WHERE id=$1`, classID)
	}()
	var calls atomic.Int32
	var unavailable atomic.Bool
	var block atomic.Bool
	entered, release := make(chan struct{}, 1), make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if unavailable.Load() {
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"detail":"test unavailable"}`))
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		switch {
		case strings.HasSuffix(r.URL.Path, "/validate"):
			ok(w, in)
		case strings.HasSuffix(r.URL.Path, "/create"):
			caps := []any{}
			for _, m := range []string{"inquiry", "assessment", "treatment", "education"} {
				caps = append(caps, map[string]any{"module": m, "score": nil, "status": "待教师复核", "decision_ids": []string{}, "count_in_formal_results": false})
			}
			view := map[string]any{"version": 0, "stage": "inquiry", "template_version": in["template_version"], "capabilities": caps}
			ok(w, map[string]any{"state": map[string]any{"template": in["template"], "view": view}, "view": view})
		case strings.HasSuffix(r.URL.Path, "/transition"):
			if block.Load() {
				entered <- struct{}{}
				<-release
			}
			state := in["state"].(map[string]any)
			view := state["view"].(map[string]any)
			if view["stage"] == "complete" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":"complete"}`))
				return
			}
			if in["command"].(map[string]any)["action"] == "advance" {
				view["stage"] = map[string]string{"inquiry": "assessment", "assessment": "reassessment", "reassessment": "complete"}[view["stage"].(string)]
			}
			view["version"] = view["version"].(float64) + 1
			ok(w, map[string]any{"state": state, "view": view})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer upstream.Close()
	cfg := config.Config{AgentURL: upstream.URL, TokenSecret: prefix}
	server := New(cfg, db)
	db2, err := store.Open(c, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	second := New(cfg, db2)
	tokens := map[string]string{"teacher": auth.IssueToken(prefix, auth.User{ID: "usr_teacher", Role: "teacher"}, time.Hour), "other": auth.IssueToken(prefix, auth.User{ID: prefix + "other", Role: "teacher"}, time.Hour), "one": auth.IssueToken(prefix, auth.User{ID: u1, Role: "student", StudentID: &s1}, time.Hour), "two": auth.IssueToken(prefix, auth.User{ID: u2, Role: "student", StudentID: &s2}, time.Hour)}
	call := func(s *Server, role, method, path string, input any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(input)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if tokens[role] != "" {
			r.Header.Set("Authorization", "Bearer "+tokens[role])
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	request := func(role, method, path string, input any, status int) map[string]any {
		t.Helper()
		w := call(server, role, method, path, input)
		if w.Code != status {
			t.Fatalf("%s %s want %d got %d %s", method, path, status, w.Code, w.Body.String())
		}
		var result map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	data := func(r map[string]any) map[string]any { t.Helper(); return r["data"].(map[string]any) }
	templatePath := "/v1/teacher/cases/" + caseID + "/journey"
	request("one", "GET", templatePath, nil, 403)
	request("other", "GET", templatePath, nil, 403)
	template := map[string]any{"private_future": "secret-v1"}
	data(request("teacher", "PUT", templatePath, map[string]any{"revision": 0, "template": template}, 200))
	request("teacher", "PUT", templatePath, map[string]any{"revision": 0, "template": template}, 409)
	request("teacher", "POST", templatePath+"/publish", map[string]any{"revision": 1, "reviewed": false}, 422)
	published := data(request("teacher", "POST", templatePath+"/publish", map[string]any{"revision": 1, "reviewed": true}, 200))["id"].(string)
	again := data(request("teacher", "POST", templatePath+"/publish", map[string]any{"revision": 1, "reviewed": true}, 200))["id"]
	if again != published {
		t.Fatal("republish duplicated immutable version")
	}
	a := data(request("teacher", "POST", "/v1/teacher/assignments", map[string]any{"title": "Journey QA", "case_id": caseID, "class_ids": []string{classID}, "journey_version_id": published}, 200))["id"].(string)
	request("other", "PATCH", "/v1/teacher/assignments/"+a, map[string]any{"status": "closed"}, 403)
	request("teacher", "POST", "/v1/teacher/assignments", map[string]any{"title": "invalid", "case_id": caseID, "class_ids": []string{classID}, "journey_version_id": published, "exam_minutes": 10}, 422)
	one := data(request("one", "POST", "/v1/student/journeys", map[string]any{"assignment_id": a}, 200))
	iid := one["id"].(string)
	endpoint := "/v1/student/journeys/" + iid
	if strings.Contains(store.JSON(one), "secret-v1") {
		t.Fatal("private template leaked")
	}
	same := data(request("one", "POST", "/v1/student/journeys", map[string]any{"assignment_id": a}, 200))
	if same["id"] != iid {
		t.Fatal("refresh did not resume")
	}
	two := data(request("two", "POST", "/v1/student/journeys", map[string]any{"assignment_id": a}, 200))
	if two["id"] == iid {
		t.Fatal("students share instance")
	}
	request("two", "GET", endpoint, nil, 404)
	request("other", "GET", "/v1/teacher/journeys/"+iid, nil, 404)
	request("teacher", "PUT", templatePath, map[string]any{"revision": 1, "template": map[string]any{"private_future": "secret-v2"}}, 200)
	var frozen string
	if err := db.DB.QueryRow(c, `SELECT state_json->'template'->>'private_future' FROM journey_instances WHERE id=$1`, iid).Scan(&frozen); err != nil || frozen != "secret-v1" {
		t.Fatalf("snapshot changed %q %v", frozen, err)
	}
	cmd := func(version int, action string) map[string]any {
		return map[string]any{"request_id": newID("request"), "version": version, "command": map[string]any{"action": action}}
	}
	op := cmd(0, "talk")
	unavailable.Store(true)
	request("one", "POST", endpoint+"/commands", op, 503)
	unavailable.Store(false)
	state := data(request("one", "GET", endpoint, nil, 200))
	if state["version"] != float64(0) {
		t.Fatal("failure mutated state")
	}
	request("one", "POST", endpoint+"/commands", op, 200)
	count := calls.Load()
	request("one", "POST", endpoint+"/commands", op, 200)
	if calls.Load() != count {
		t.Fatal("retry called model twice")
	}
	modified := map[string]any{"request_id": op["request_id"], "version": 0, "command": map[string]any{"action": "advance"}}
	request("one", "POST", endpoint+"/commands", modified, 409)
	request("one", "POST", endpoint+"/commands", cmd(0, "talk"), 409)
	block.Store(true)
	concurrent := cmd(1, "talk")
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- call(server, "one", "POST", endpoint+"/commands", concurrent) }()
	<-entered
	w := call(second, "one", "POST", endpoint+"/commands", concurrent)
	if w.Code != 409 {
		t.Fatalf("cross-server concurrency not locked: %d", w.Code)
	}
	close(release)
	if w = (<-done); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	block.Store(false)
	exec(`UPDATE assignments SET deadline=$2 WHERE id=$1`, a, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339))
	request("one", "POST", endpoint+"/commands", cmd(2, "talk"), 403)
	state = data(request("one", "GET", endpoint, nil, 200))
	if state["can_write"] != false {
		t.Fatal("expired writable")
	}
	exec(`UPDATE assignments SET deadline=NULL WHERE id=$1`, a)
	exec(`UPDATE classes SET is_archived=1 WHERE id=$1`, classID)
	request("one", "POST", endpoint+"/commands", cmd(2, "talk"), 403)
	exec(`UPDATE classes SET is_archived=0 WHERE id=$1`, classID)
	exec(`DELETE FROM assignment_classes WHERE assignment_id=$1`, a)
	request("one", "POST", endpoint+"/commands", cmd(2, "talk"), 403)
	exec(`INSERT INTO assignment_classes VALUES($1,$2)`, a, classID)
	request("one", "POST", "/v1/submissions", map[string]any{"case_id": caseID, "assignment_id": a, "module": "assessment", "payload": map[string]any{}}, 422)
	reviewPath := "/v1/teacher/journeys/" + iid + "/review"
	review := map[string]any{"request_id": newID("review"), "reviews": []any{map[string]any{"module": "inquiry", "score": 0, "reason": "evidence1"}, map[string]any{"module": "assessment", "score": 80, "reason": "evidence2"}, map[string]any{"module": "treatment", "score": 85, "reason": "evidence3"}}}
	request("teacher", "POST", reviewPath, review, 409)
	for version := 2; version < 5; version++ {
		op = cmd(version, "advance")
		request("one", "POST", endpoint+"/commands", op, 200)
	}
	request("one", "POST", endpoint+"/commands", op, 200)
	request("one", "POST", endpoint+"/commands", cmd(5, "advance"), 422)
	request("teacher", "POST", reviewPath, map[string]any{"request_id": newID("review"), "reviews": []any{map[string]any{"module": "inquiry", "reason": "missing score"}}}, 422)
	request("teacher", "POST", reviewPath, map[string]any{"request_id": newID("review"), "reviews": []any{map[string]any{"module": "education", "score": 80, "reason": "not practiced"}}}, 422)
	request("teacher", "POST", reviewPath, review, 200)
	request("teacher", "POST", reviewPath, review, 200)
	var records, withoutAI int
	if err := db.DB.QueryRow(c, `SELECT count(*),count(*) FILTER(WHERE ai_score IS NULL) FROM submissions WHERE journey_instance_id=$1`, iid).Scan(&records, &withoutAI); err != nil || records != 3 || withoutAI != 3 {
		t.Fatalf("invalid grade count %d/%d %v", records, withoutAI, err)
	}
	var sid string
	_ = db.DB.QueryRow(c, `SELECT id FROM submissions WHERE journey_instance_id=$1 AND module='inquiry'`, iid).Scan(&sid)
	request("other", "POST", "/v1/teacher/submissions/"+sid+"/adjust", map[string]any{"score": 50, "reason": "unauthorized"}, 403)
	request("teacher", "POST", "/v1/teacher/submissions/"+sid+"/adjust", map[string]any{"score": 101, "reason": "out of range"}, 422)
	request("teacher", "POST", "/v1/teacher/submissions/"+sid+"/adjust", map[string]any{"score": 76, "reason": "review changed"}, 200)
	state = data(request("one", "GET", endpoint, nil, 200))
	caps := state["capabilities"].([]any)
	if caps[0].(map[string]any)["score"] != float64(76) || caps[3].(map[string]any)["score"] != nil {
		t.Fatal("adjustment or education missingness lost")
	}
	request("other", "GET", "/v1/teacher/submissions/"+sid, nil, 404)
	bootstrapDB, openErr := store.Open(c, os.Getenv("REHAB_TEST_DATABASE_URL"))
	if openErr != nil {
		t.Fatal(openErr)
	}
	defer bootstrapDB.Close()
	server = New(cfg, bootstrapDB)
	otherData := data(request("other", "GET", "/v1/teacher/bootstrap", nil, 200))
	if strings.Contains(store.JSON(otherData["submissions"]), iid) {
		t.Fatal("bootstrap leaked another teacher's journey evidence")
	}
	request("one", "GET", "/v1/student/submissions", nil, 200)
	request("teacher", "GET", "/v1/teacher/bootstrap", nil, 200)
	if end := data(request("two", "GET", "/v1/student/journeys/"+two["id"].(string), nil, 200)); end["version"] != float64(0) || end["stage"] != "inquiry" {
		t.Fatal("student B changed")
	}
}
