package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDemoCaseRepairPreservesTeacherEditsAndIsIdempotent(t *testing.T) {
	dsn := os.Getenv("REHAB_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set REHAB_TEST_DATABASE_URL to run isolated PostgreSQL regression")
	}
	ctx := context.Background()
	admin, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal("cannot open integration database")
	}
	t.Cleanup(admin.Close)
	schema := fmt.Sprintf("test_demo_case_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = admin.DB.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.DB.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error("cannot remove isolated test schema")
		}
	})
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid integration database configuration")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal("cannot open isolated pool")
	}
	db := &Store{DB: pool}
	t.Cleanup(db.Close)
	_, err = pool.Exec(ctx, `CREATE TABLE cases(id TEXT PRIMARY KEY,title TEXT,patient_json TEXT,content_json TEXT,tags_json TEXT,updated_at TEXT); CREATE TABLE audit_logs(id BIGSERIAL,actor_id TEXT,action TEXT,resource TEXT,resource_id TEXT,detail_json TEXT,created_at TEXT)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO cases VALUES('case_demo',$1,$2,'{"chief":"teacher edited"}','["脑卒中","康复评定"]','original timestamp')`, legacyDemoTitle, legacyDemoPatient)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.upgradeLegacyDemoCase(ctx); err != nil {
		t.Fatal(err)
	}
	var content string
	if err = pool.QueryRow(ctx, "SELECT content_json FROM cases WHERE id='case_demo'").Scan(&content); err != nil || !strings.Contains(content, "teacher edited") {
		t.Fatal("repair overwrote teacher-edited content")
	}
	if _, err = pool.Exec(ctx, "UPDATE cases SET content_json=$1 WHERE id='case_demo'", legacyDemoContent); err != nil {
		t.Fatal(err)
	}
	if err = db.upgradeLegacyDemoCase(ctx); err != nil {
		t.Fatal(err)
	}
	if err = db.upgradeLegacyDemoCase(ctx); err != nil {
		t.Fatal(err)
	}
	var title, before string
	var auditCount int
	if err = pool.QueryRow(ctx, "SELECT title,content_json FROM cases WHERE id='case_demo'").Scan(&title, &content); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(title, "教学虚拟") || !strings.Contains(content, "杯子") {
		t.Fatal("repaired teaching case lacks explicit interview facts")
	}
	if err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM audit_logs").Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatal("repair must be idempotent")
	}
	if err = pool.QueryRow(ctx, "SELECT detail_json::jsonb->'before'->>'content_json' FROM audit_logs LIMIT 1").Scan(&before); err != nil || before != legacyDemoContent {
		t.Fatal("original case must be retained for rollback")
	}
	rollback, err := os.ReadFile(filepath.Join("..", "..", "migrations", "004_demo_case_rollback.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, string(rollback)); err != nil {
		t.Fatal(err)
	}
	if err = db.upgradeLegacyDemoCase(ctx); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, "SELECT title,content_json FROM cases WHERE id='case_demo'").Scan(&title, &content); err != nil || title != legacyDemoTitle || content != legacyDemoContent {
		t.Fatal("rollback must restore original data and prevent automatic re-upgrade")
	}
}
