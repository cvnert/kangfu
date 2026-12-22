package httpapi

import (
	"context"
	"net/http/httptest"
	"os"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
	"testing"
	"time"
)

func TestCatalogDeletionPreservesReferencedHistoryAndRoleBoundary(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL")
	}
	db, err := store.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal("database unavailable")
	}
	t.Cleanup(db.Close)
	rt, dis := newID("qa_parity_type"), newID("qa_parity_disease")
	_, err = db.DB.Exec(context.Background(), "INSERT INTO rehab_types VALUES($1,$1,0,1)", rt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.DB.Exec(context.Background(), "DELETE FROM diseases WHERE id=$1", dis)
		db.DB.Exec(context.Background(), "DELETE FROM rehab_types WHERE id=$1", rt)
	})
	_, err = db.DB.Exec(context.Background(), "INSERT INTO diseases VALUES($1,$2,$1,0)", dis, rt)
	if err != nil {
		t.Fatal(err)
	}
	s := New(config.Config{TokenSecret: "qa-parity-secret"}, db)
	run := func(kind, id string) int {
		r := httptest.NewRequest("DELETE", "/", nil)
		r.SetPathValue("kind", kind)
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		s.deleteCatalogItem(w, r, nil)
		return w.Code
	}
	if code := run("types", rt); code != 409 {
		t.Fatalf("referenced type must remain, got %d", code)
	}
	if code := run("types;DELETE FROM users", rt); code != 404 {
		t.Fatalf("invalid resource must be rejected, got %d", code)
	}
	token := auth.IssueToken("qa-parity-secret", auth.User{ID: "qa", Username: "qa", Role: "student"}, time.Hour)
	r := httptest.NewRequest("DELETE", "/v1/teacher/catalog/diseases/"+dis, nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("student deletion must be forbidden, got %d", w.Code)
	}
	if code := run("diseases", dis); code != 200 {
		t.Fatalf("unused disease should delete, got %d", code)
	}
	if code := run("types", rt); code != 200 {
		t.Fatalf("unused type should delete, got %d", code)
	}
}
