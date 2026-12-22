package httpapi

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestCreateStudentConflictRollsBack(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal("database unavailable")
	}
	t.Cleanup(db.Close)
	var classID, username string
	_ = db.DB.QueryRow(context.Background(), "SELECT id FROM classes WHERE is_archived=0 LIMIT 1").Scan(&classID)
	username = newID("qa_login_collision")
	_, err = db.DB.Exec(context.Background(), "INSERT INTO users VALUES($1,$2,'test-hash','teacher','QA',NULL,$3)", username, username, now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB.Exec(context.Background(), "DELETE FROM students WHERE sid=$1", username)
		_, _ = db.DB.Exec(context.Background(), "DELETE FROM users WHERE id=$1", username)
	})
	s := New(config.Config{}, db)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"sid":"`+username+`","name":"事务测试","sex":"男","class_id":"`+classID+`"}`))
	s.createStudent(w, r, nil)
	if w.Code != 409 {
		t.Fatalf("username conflict should be rejected: %d", w.Code)
	}
	var count int
	_ = db.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM students WHERE sid=$1", username).Scan(&count)
	if count != 0 {
		t.Fatal("login conflict must not leave a student without a usable account")
	}
}

func TestAssignmentSubmissionChecksClassAndStatusBeforeScoring(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal("database unavailable")
	}
	t.Cleanup(db.Close)
	var studentID, caseID, classID, semesterID string
	_ = db.DB.QueryRow(context.Background(), "SELECT id,class_id,semester_id FROM students LIMIT 1").Scan(&studentID, &classID, &semesterID)
	_ = db.DB.QueryRow(context.Background(), "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID)
	assignmentID := newID("qa_assignment")
	_, err = db.DB.Exec(context.Background(), "INSERT INTO assignments(id,title,case_id,semester_id,deadline,status,created_by,created_at) VALUES($1,'QA',$2,$3,NULL,'closed','test',$4)", assignmentID, caseID, semesterID, now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.DB.Exec(context.Background(), "DELETE FROM assignments WHERE id=$1", assignmentID) })
	s := New(config.Config{}, db)
	send := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"assignment_id":"`+assignmentID+`","case_id":"`+caseID+`","module":"assessment","payload":{}}`))
		s.createSubmission(w, r, map[string]any{"student_id": studentID})
		return w
	}
	if w := send(); w.Code != 403 && w.Code != 422 {
		t.Fatalf("unassigned class must fail before model call: %d", w.Code)
	}
	_, err = db.DB.Exec(context.Background(), "INSERT INTO assignment_classes VALUES($1,$2)", assignmentID, classID)
	if err != nil {
		t.Fatal(err)
	}
	if w := send(); w.Code != 422 {
		t.Fatalf("closed assignment must reject submission: %d", w.Code)
	}
}
