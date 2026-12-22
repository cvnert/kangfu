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
	"testing"
	"time"
)

func TestTeachingWorkflow(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := context.Background()
	prefix := newID("workflow_qa")
	class1, class2 := prefix+"_class1", prefix+"_class2"
	student1, student2 := prefix+"_student1", prefix+"_student2"
	user1, user2 := prefix+"_user1", prefix+"_user2"
	assignment := prefix + "_assignment"
	original := prefix + "_original"
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.DB.Exec(c, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, class := range []string{class1, class2} {
		exec(`INSERT INTO classes(id,name,grade,major,teacher,semester_id,created_at) VALUES($1,$1,'QA','QA','QA','sem_demo',$2)`, class, now())
	}
	for i, pair := range [][3]string{{student1, user1, class1}, {student2, user2, class2}} {
		exec(`INSERT INTO students(id,sid,name,class_id,semester_id,status,password_hash,created_at) VALUES($1,$1,$2,$3,'sem_demo','active','unused',$4)`, pair[0], fmt.Sprint("QA", i), pair[2], now())
		exec(`INSERT INTO users(id,username,password_hash,role,display_name,student_id,created_at) VALUES($1,$1,'unused','student','QA',$2,$3)`, pair[1], pair[0], now())
	}
	defer func() {
		exec(`DELETE FROM announcements WHERE class_ids && $1`, []string{class1, class2})
		exec(`DELETE FROM notifications WHERE recipient_id=ANY($1) OR event_key LIKE $2`, []string{user1, user2}, prefix+"%")
		exec(`DELETE FROM education_sessions WHERE student_id=ANY($1)`, []string{student1, student2})
		exec(`DELETE FROM submissions WHERE student_id=ANY($1)`, []string{student1, student2})
		exec(`DELETE FROM inquiry_sessions WHERE student_id=ANY($1)`, []string{student1, student2})
		exec(`DELETE FROM assignments WHERE id=$1 OR id IN(SELECT assignment_id FROM assignment_classes WHERE class_id=ANY($2))`, assignment, []string{class1, class2})
		exec(`DELETE FROM users WHERE id=ANY($1)`, []string{user1, user2})
		exec(`DELETE FROM students WHERE id=ANY($1)`, []string{student1, student2})
		exec(`DELETE FROM classes WHERE id=ANY($1)`, []string{class1, class2})
	}()
	calls := 0
	unavailable := false
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if unavailable {
			w.WriteHeader(503)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/training/questions") {
			ok(w, map[string]any{"stem": "QA question", "options": []string{"A", "B", "C", "D"}, "answer_index": 0, "explanation": "QA explanation"})
			return
		}
		ok(w, map[string]any{"score": 88, "dimensions": []any{}, "suggestions": []string{"QA feedback"}})
	}))
	defer upstream.Close()
	s := New(config.Config{AgentURL: upstream.URL, TokenSecret: prefix}, db)
	tokens := map[string]string{"teacher": auth.IssueToken(prefix, auth.User{ID: "usr_teacher", Role: "teacher"}, time.Hour), "one": auth.IssueToken(prefix, auth.User{ID: user1, Role: "student", StudentID: &student1}, time.Hour), "two": auth.IssueToken(prefix, auth.User{ID: user2, Role: "student", StudentID: &student2}, time.Hour)}
	call := func(role, method, path string, input any, status int) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(input)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if token := tokens[role]; token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s expected %d got %d %s", method, path, status, w.Code, w.Body.String())
		}
		var result map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	data := func(result map[string]any) map[string]any {
		t.Helper()
		v, ok := result["data"].(map[string]any)
		if !ok {
			t.Fatalf("unexpected response %+v", result)
		}
		return v
	}
	t.Run("training persists and isolates answers", func(t *testing.T) {
		call("", "GET", "/v1/student/training/records", nil, 401)
		call("teacher", "GET", "/v1/student/training/records", nil, 403)
		q := data(call("one", "POST", "/v1/student/training/records", map[string]any{"module": "assessment", "topic": "QA"}, 200))
		key := q["id"].(string)
		if _, leak := q["answer_index"]; leak {
			t.Fatal("new questions must not reveal answers")
		}
		detail := data(call("one", "GET", "/v1/student/training/records/"+key, nil, 200))
		if detail["answer_index"] != nil {
			t.Fatal("unanswered detail exposed answer")
		}
		call("two", "GET", "/v1/student/training/records/"+key, nil, 404)
		call("two", "PATCH", "/v1/student/training/records/"+key, map[string]any{"favorite": true}, 404)
		endpoint := "/v1/student/training/records/" + key + "/attempts"
		answer := map[string]any{"choice": 2, "request_id": "qa_attempt_1"}
		call("one", "POST", endpoint, answer, 200)
		call("one", "POST", endpoint, answer, 200)
		var count int
		_ = db.DB.QueryRow(c, `SELECT count(*) FROM training_attempts WHERE record_id=$1`, key).Scan(&count)
		if count != 1 {
			t.Fatal("retry created duplicate attempts")
		}
		call("one", "POST", endpoint, map[string]any{"choice": 0, "request_id": "qa_attempt_1"}, 409)
		before := calls
		answer = data(call("one", "POST", endpoint, map[string]any{"choice": 0, "request_id": "qa_attempt_2"}, 200))
		if answer["correct"] != true || calls != before {
			t.Fatal("retry should grade stored answer without model")
		}
		call("one", "PATCH", "/v1/student/training/records/"+key, map[string]any{"favorite": true, "mastered": true}, 200)
		call("one", "POST", endpoint, map[string]any{"choice": 2, "request_id": "qa_attempt_1"}, 200)
		records := data(call("one", "GET", "/v1/student/training/records?wrong=1", nil, 200))
		if len(records["items"].([]any)) != 0 {
			t.Fatal("mastered item should leave pending wrong book")
		}
		call("one", "POST", endpoint, map[string]any{"choice": 1, "request_id": "qa_attempt_3"}, 200)
		records = data(call("one", "GET", "/v1/student/training/records?wrong=1&favorite=1", nil, 200))
		if len(records["items"].([]any)) != 1 {
			t.Fatal("new wrong answer should restore pending review")
		}
		records = data(call("two", "GET", "/v1/student/training/records", nil, 200))
		if len(records["items"].([]any)) != 0 {
			t.Fatal("student saw another student's history")
		}
	})
	t.Run("class announcements and inbox permissions", func(t *testing.T) {
		notice := map[string]any{"title": "QA announcement", "content": "Only class one", "class_ids": []string{class1}}
		call("one", "POST", "/v1/teacher/announcements", notice, 403)
		call("teacher", "POST", "/v1/teacher/announcements", notice, 200)
		inbox := data(call("one", "GET", "/v1/notifications", nil, 200))
		items := inbox["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("unexpected announcement count %d", len(items))
		}
		key := items[0].(map[string]any)["id"].(string)
		other := data(call("two", "GET", "/v1/notifications", nil, 200))
		if len(other["items"].([]any)) != 0 {
			t.Fatal("announcement reached wrong class")
		}
		call("two", "POST", "/v1/notifications/"+key+"/read", map[string]any{}, 404)
		call("one", "POST", "/v1/notifications/"+key+"/read", map[string]any{}, 200)
		summary := data(call("one", "GET", "/v1/notifications?summary=1", nil, 200))
		if summary["unread"] != float64(0) {
			t.Fatal("read state did not persist")
		}
		newAssignment := map[string]any{"title": "QA assignment", "case_id": "case_demo", "class_ids": []string{class1}}
		call("teacher", "POST", "/v1/teacher/assignments", newAssignment, 200)
		summary = data(call("one", "GET", "/v1/notifications?summary=1", nil, 200))
		if summary["unread"] != float64(1) {
			t.Fatal("new assignment notification absent")
		}
	})
	t.Run("revision deadline ownership immutability and retry", func(t *testing.T) {
		exec(`INSERT INTO assignments(id,title,case_id,semester_id,status,created_by,created_at) VALUES($1,'QA closed','case_demo','sem_demo','closed','usr_teacher',$2)`, assignment, now())
		exec(`INSERT INTO assignment_classes VALUES($1,$2)`, assignment, class1)
		originalPayload := `{"shortTerm":"original","longTerm":"original long","plan":[{"issue":"original issue","basis":"original basis","op":"original plan"}],"notes":"original notes"}`
		exec(`INSERT INTO submissions(id,assignment_id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,submitted_at) VALUES($1,$2,'case_demo',$3,'treatment',$4,'[]','[]',50,$5)`, original, assignment, student1, originalPayload, now())
		request := map[string]any{"reason": "Specify goals and dosage", "deadline": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}
		path := "/v1/teacher/submissions/" + original + "/revision"
		call("one", "POST", path, request, 403)
		rev := data(call("teacher", "POST", path, request, 200))["id"].(string)
		payload := map[string]any{"shortTerm": "revised", "longTerm": "later", "plan": []any{map[string]string{"issue": "issue", "basis": "basis", "op": "operation"}}, "notes": "safety"}
		submit := map[string]any{"assignment_id": assignment, "case_id": "case_demo", "module": "treatment", "payload": payload}
		call("one", "POST", "/v1/submissions", submit, 422)
		submit["revision_id"] = rev
		call("two", "POST", "/v1/submissions", submit, 403)
		submit["module"] = "assessment"
		call("one", "POST", "/v1/submissions", submit, 403)
		submit["module"] = "treatment"
		exec(`UPDATE revision_requests SET deadline=clock_timestamp()-interval '1 minute' WHERE id=$1`, rev)
		call("one", "POST", "/v1/submissions", submit, 403)
		call("teacher", "POST", path, request, 200)
		unavailable = true
		call("one", "POST", "/v1/submissions", submit, 503)
		unavailable = false
		result := data(call("one", "POST", "/v1/submissions", submit, 200))
		newID := result["id"].(string)
		before := calls
		duplicate := data(call("one", "POST", "/v1/submissions", submit, 200))
		if duplicate["id"] != newID || calls != before {
			t.Fatal("revision retry scored or duplicated")
		}
		var old string
		var oldScore float64
		_ = db.DB.QueryRow(c, `SELECT payload_json,ai_score FROM submissions WHERE id=$1`, original).Scan(&old, &oldScore)
		if old != originalPayload || oldScore != 50 {
			t.Fatal("original submission overwritten")
		}
		var parent string
		_ = db.DB.QueryRow(c, `SELECT payload_json::jsonb->>'revision_of' FROM submissions WHERE id=$1`, newID).Scan(&parent)
		if parent != original {
			t.Fatal("missing revision relationship")
		}
		call("teacher", "POST", path, request, 409)
		exec(`UPDATE assignments SET exam_minutes=10 WHERE id=$1`, assignment)
		call("teacher", "POST", "/v1/teacher/submissions/"+newID+"/revision", request, 422)
	})
	t.Run("conversation revisions require fresh canonical sessions", func(t *testing.T) {
		exec(`UPDATE assignments SET exam_minutes=0 WHERE id=$1`, assignment)
		for _, module := range []string{"inquiry", "education"} {
			record := prefix + "_" + module
			exec(`INSERT INTO submissions(id,assignment_id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,submitted_at) VALUES($1,$2,'case_demo',$3,$4,'{}','[]','[]',50,$5)`, record, assignment, student1, module, now())
			rev := data(call("teacher", "POST", "/v1/teacher/submissions/"+record+"/revision", map[string]any{"reason": "QA redo conversation", "deadline": time.Now().Add(time.Hour).Format(time.RFC3339)}, 200))["id"].(string)
			session := prefix + "_" + module + "_session"
			submit := map[string]any{"case_id": "case_demo", "assignment_id": assignment, "module": module, "revision_id": rev, "payload": map[string]any{"session_id": session, "version": 1}}
			call("one", "POST", "/v1/submissions", submit, 422)
			if module == "education" {
				scope := map[string]any{"case_id": "case_demo", "assignment_id": assignment}
				call("one", "POST", "/v1/student/education/sessions", scope, 403)
				call("two", "POST", "/v1/student/education/sessions?revision_id="+rev, scope, 403)
				fresh := data(call("one", "POST", "/v1/student/education/sessions?revision_id="+rev, scope, 200))
				session = fresh["id"].(string)
				state := educationSession{ID: session, Questions: []educationQuestion{{Role: "patient", Text: "QA question"}}, Goals: []string{"QA goal"}, Transcript: []educationTurn{{RequestID: "qa1", Role: "patient", Question: "QA question", Answer: "QA student answer", Reply: "QA patient reply"}}}
				exec(`UPDATE education_sessions SET state_json=$2,version=1,started_at=$3 WHERE id=$1`, session, store.JSON(state), time.Now().Add(-time.Hour).Format(time.RFC3339))
			} else {
				exec(`INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at) VALUES($1,'case_demo',$2,'active',$3)`, session, student1, time.Now().Add(-time.Hour).Format(time.RFC3339))
				exec(`INSERT INTO inquiry_messages(id,session_id,role,content,created_at) VALUES($1,$2,'student','QA question',$3),($4,$2,'patient','QA reply',$3)`, session+"1", session, now(), session+"2")
			}
			submit["payload"] = map[string]any{"session_id": session, "version": 1, "messages": []any{map[string]string{"role": "student", "text": "CLIENT FORGED"}}}
			call("one", "POST", "/v1/submissions", submit, 422)
			table := "inquiry_sessions"
			if module == "education" {
				table = "education_sessions"
			}
			exec(`UPDATE `+table+` SET started_at=$2 WHERE id=$1`, session, now())
			result := data(call("one", "POST", "/v1/submissions", submit, 200))
			submitted := result["id"].(string)
			var raw string
			_ = db.DB.QueryRow(c, `SELECT payload_json FROM submissions WHERE id=$1`, submitted).Scan(&raw)
			if strings.Contains(raw, "CLIENT FORGED") || !strings.Contains(raw, "QA") {
				t.Fatal("conversation was not canonical")
			}
			if module == "inquiry" {
				before := data(call("one", "GET", "/v1/notifications?summary=1", nil, 200))["unread"].(float64)
				call("teacher", "POST", "/v1/teacher/submissions/"+submitted+"/comment", map[string]any{"index": 0, "text": "QA comment"}, 200)
				after := data(call("one", "GET", "/v1/notifications?summary=1", nil, 200))["unread"].(float64)
				if after != before+1 {
					t.Fatal("teacher comment did not notify student")
				}
			}
		}
	})

}
