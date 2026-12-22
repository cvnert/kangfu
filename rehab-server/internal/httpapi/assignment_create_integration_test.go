package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
	"testing"
)

func TestAssignmentCreateUsesSelectedSemesterAndIsAtomic(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal("database unavailable")
	}
	t.Cleanup(db.Close)
	var classID, semesterID, caseID string
	if err = db.DB.QueryRow(context.Background(), "SELECT c.id,c.semester_id FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.is_archived=0 AND se.is_archived=0 LIMIT 1").Scan(&classID, &semesterID); err != nil {
		t.Fatal(err)
	}
	if err = db.DB.QueryRow(context.Background(), "SELECT id FROM cases WHERE status='published' LIMIT 1").Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	title := newID("qa_parity_assignment")
	t.Cleanup(func() { db.DB.Exec(context.Background(), "DELETE FROM assignments WHERE title=$1", title) })
	s := New(config.Config{}, db)
	run := func(semester string, classes []string) *httptest.ResponseRecorder {
		payload, _ := json.Marshal(map[string]any{"title": title, "case_id": caseID, "semester_id": semester, "class_ids": classes})
		r := httptest.NewRequest("POST", "/", bytes.NewReader(payload))
		w := httptest.NewRecorder()
		s.createAssignment(w, r, map[string]any{"sub": "qa_parity"})
		return w
	}
	if w := run(semesterID, []string{classID, "missing-class"}); w.Code != 422 {
		t.Fatalf("invalid class: %d", w.Code)
	}
	var count int
	db.DB.QueryRow(context.Background(), "SELECT count(*) FROM assignments WHERE title=$1", title).Scan(&count)
	if count != 0 {
		t.Fatal("invalid class left a partial assignment")
	}
	if w := run("wrong-semester", []string{classID}); w.Code != 422 {
		t.Fatalf("semester boundary: %d", w.Code)
	}
	if w := run(semesterID, []string{classID, classID}); w.Code != 200 {
		t.Fatalf("selected semester must be accepted: %s", w.Body.String())
	}
	db.DB.QueryRow(context.Background(), "SELECT count(*) FROM assignment_classes ac JOIN assignments a ON a.id=ac.assignment_id WHERE a.title=$1 AND a.semester_id=$2", title, semesterID).Scan(&count)
	if count != 1 {
		t.Fatalf("duplicate class must produce one link: %d", count)
	}
}
