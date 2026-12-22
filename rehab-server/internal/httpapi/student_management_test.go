package httpapi

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

func TestStudentLifecycleAndRoleBoundaries(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal("database unavailable")
	}
	t.Cleanup(db.Close)
	var classID, semesterID string
	if err = db.DB.QueryRow(context.Background(), "SELECT id,semester_id FROM classes WHERE is_archived=0 LIMIT 1").Scan(&classID, &semesterID); err != nil {
		t.Fatal(err)
	}
	sid := newID("qa_student")
	studentID := newID("qa_profile")
	hash := auth.HashPassword("original-test-password")
	_, err = db.DB.Exec(context.Background(), "INSERT INTO students(id,sid,name,sex,class_id,semester_id,status,password_hash,created_at) VALUES($1,$2,'测试','男',$3,$4,'active',$5,$6)", studentID, sid, classID, semesterID, hash, now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.DB.Exec(context.Background(), "INSERT INTO users VALUES($1,$2,$3,'student','测试',$4,$5)", newID("qa_user"), sid, hash, studentID, now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB.Exec(context.Background(), "DELETE FROM users WHERE student_id=$1", studentID)
		_, _ = db.DB.Exec(context.Background(), "DELETE FROM students WHERE id=$1", studentID)
	})
	secret := "isolated-test-secret"
	s := New(config.Config{TokenSecret: secret}, db)
	token := auth.IssueToken(secret, auth.User{ID: "test_teacher", Username: "test_teacher", Role: "teacher"}, time.Hour)
	studentToken := auth.IssueToken(secret, auth.User{ID: "qa", Username: sid, Role: "student", StudentID: &studentID}, time.Hour)
	request := func(method, path, body, credential string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("Authorization", "Bearer "+credential)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	path := "/v1/teacher/students/" + studentID
	if w := request("PATCH", path, `{"name":"越权"}`, studentToken); w.Code != 403 {
		t.Fatalf("student cannot edit roster: %d", w.Code)
	}
	if w := request("PATCH", path, `{"name":"新姓名","password":"new-test-password"}`, token); w.Code != 200 {
		t.Fatalf("patch must succeed: %s", w.Body.String())
	}
	var storedName, studentHash, userHash string
	_ = db.DB.QueryRow(context.Background(), "SELECT st.name,st.password_hash,u.password_hash FROM students st JOIN users u ON u.student_id=st.id WHERE st.id=$1", studentID).Scan(&storedName, &studentHash, &userHash)
	if storedName != "新姓名" || !auth.VerifyPassword("new-test-password", studentHash) || studentHash != userHash {
		t.Fatal("profile and login credential must update atomically")
	}
	if w := request("PATCH", path, `{"status":"disabled"}`, token); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if w := request("POST", "/v1/auth/login", `{"username":"`+sid+`","password":"new-test-password"}`, ""); w.Code != 403 {
		t.Fatalf("disabled login must fail: %d", w.Code)
	}
	if w := request("GET", "/v1/student/cases", "", studentToken); w.Code != 403 {
		t.Fatalf("disabled existing session must fail: %d", w.Code)
	}
	if w := request("PATCH", path, `{"status":"forged-role"}`, token); w.Code != 422 {
		t.Fatalf("invalid status must fail: %d", w.Code)
	}
	if w := request("DELETE", path, "", token); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if w := request("GET", "/v1/auth/me", "", studentToken); w.Code != 401 && w.Code != 403 {
		t.Fatalf("deleted student's token must be rejected: %d", w.Code)
	}
}
