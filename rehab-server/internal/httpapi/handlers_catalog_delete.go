package httpapi

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
)

// SQL identifiers come only from this fixed allowlist, never from request text.
func (s *Server) deleteCatalogItem(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	tables := map[string]string{"cases": "cases", "classes": "classes", "types": "rehab_types", "diseases": "diseases", "dimensions": "dimensions"}
	table, allowed := tables[r.PathValue("kind")]
	if !allowed {
		fail(w, 404, "not_found", "该资源不支持删除")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "开启事务失败")
		return
	}
	defer tx.Rollback(ctx(r))
	if table == "classes" {
		var archived bool
		err = tx.QueryRow(ctx(r), `SELECT (c.is_archived=1 OR se.is_archived=1) FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1 FOR UPDATE OF c`, id(r)).Scan(&archived)
		if err != nil {
			fail(w, 404, "not_found", "班级不存在")
			return
		}
		if archived {
			fail(w, 409, "archived", "已归档班级不可删除")
			return
		}
	}
	result, err := tx.Exec(ctx(r), "DELETE FROM "+table+" WHERE id=$1", id(r))
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23503" {
			fail(w, 409, "referenced", "该条目仍被学生、病例、作业或实训记录引用，不能删除。请使用停用或下架以保留历史。")
		} else {
			fail(w, 422, "delete_failed", "删除失败，请刷新后重试")
		}
		return
	}
	if result.RowsAffected() == 0 {
		fail(w, 404, "not_found", "条目不存在或已删除")
		return
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存删除操作失败")
		return
	}
	ok(w, map[string]bool{"deleted": true})
}
