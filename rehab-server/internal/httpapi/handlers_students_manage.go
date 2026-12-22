package httpapi

import (
	"net/http"
	"strings"

	"rehab-platform/server/internal/auth"
)

type studentPatch struct {
	Name     *string `json:"name"`
	Sex      *string `json:"sex"`
	ClassID  *string `json:"class_id"`
	Status   *string `json:"status"`
	Password *string `json:"password"`
}

func (s *Server) updateStudent(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var in studentPatch
	if body(r, &in) != nil || (in.Name == nil && in.Sex == nil && in.ClassID == nil && in.Status == nil && in.Password == nil) {
		fail(w, 422, "validation_error", "请提供需要修改的学生信息")
		return
	}
	if in.Status != nil && *in.Status != "active" && *in.Status != "disabled" {
		fail(w, 422, "validation_error", "账号状态无效")
		return
	}
	if in.Name != nil && (strings.TrimSpace(*in.Name) == "" || len([]rune(*in.Name)) > 100) {
		fail(w, 422, "validation_error", "姓名应为 1–100 字")
		return
	}
	if in.Password != nil && (len([]rune(*in.Password)) < 6 || len([]rune(*in.Password)) > 200) {
		fail(w, 422, "validation_error", "密码长度应为 6–200 位")
		return
	}
	if in.Sex != nil && *in.Sex != "男" && *in.Sex != "女" && *in.Sex != "未知" {
		fail(w, 422, "validation_error", "性别无效")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "开启事务失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	var name, sex, classID, semesterID, status, hash string
	var archived int
	err = tx.QueryRow(ctx(r), "SELECT st.name,COALESCE(st.sex,''),st.class_id,st.semester_id,st.status,st.password_hash,GREATEST(c.is_archived,se.is_archived) FROM students st JOIN classes c ON c.id=st.class_id JOIN semesters se ON se.id=st.semester_id WHERE st.id=$1 FOR UPDATE OF st", id(r)).Scan(&name, &sex, &classID, &semesterID, &status, &hash, &archived)
	if err != nil {
		fail(w, 404, "not_found", "学生不存在")
		return
	}
	if archived != 0 {
		fail(w, 409, "archived", "归档班级不可修改")
		return
	}
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
	}
	if in.Sex != nil {
		sex = *in.Sex
	}
	if in.Status != nil {
		status = *in.Status
	}
	if in.Password != nil {
		hash = auth.HashPassword(*in.Password)
	}
	if in.ClassID != nil {
		classID = *in.ClassID
		if err = tx.QueryRow(ctx(r), "SELECT c.semester_id,GREATEST(c.is_archived,se.is_archived) FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1", classID).Scan(&semesterID, &archived); err != nil {
			fail(w, 422, "validation_error", "目标班级不存在")
			return
		}
		if archived != 0 {
			fail(w, 409, "archived", "不能转入归档班级")
			return
		}
	}
	_, err = tx.Exec(ctx(r), "UPDATE students SET name=$1,sex=$2,class_id=$3,semester_id=$4,status=$5,password_hash=$6 WHERE id=$7", name, sex, classID, semesterID, status, hash, id(r))
	if err == nil {
		_, err = tx.Exec(ctx(r), "UPDATE users SET display_name=$1,password_hash=$2 WHERE student_id=$3", name, hash, id(r))
	}
	if err != nil {
		fail(w, 500, "database_error", "保存学生失败")
		return
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存学生失败")
		return
	}
	ok(w, map[string]any{"id": id(r), "updated": true})
}

func (s *Server) deleteStudent(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "开启事务失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	var archived int
	if err = tx.QueryRow(ctx(r), "SELECT GREATEST(c.is_archived,se.is_archived) FROM students st JOIN classes c ON c.id=st.class_id JOIN semesters se ON se.id=st.semester_id WHERE st.id=$1 FOR UPDATE OF st", id(r)).Scan(&archived); err != nil {
		fail(w, 404, "not_found", "学生不存在")
		return
	}
	if archived != 0 {
		fail(w, 409, "archived", "归档学生不可删除")
		return
	}
	var history bool
	if err = tx.QueryRow(ctx(r), "SELECT EXISTS(SELECT 1 FROM submissions WHERE student_id=$1 UNION ALL SELECT 1 FROM inquiry_sessions WHERE student_id=$1)", id(r)).Scan(&history); err != nil {
		fail(w, 500, "database_error", "检查实训记录失败")
		return
	}
	if history {
		fail(w, 409, "has_history", "学生已有实训记录，请使用停用以保留历史成绩")
		return
	}
	_, err = tx.Exec(ctx(r), "DELETE FROM users WHERE student_id=$1", id(r))
	if err == nil {
		_, err = tx.Exec(ctx(r), "DELETE FROM students WHERE id=$1", id(r))
	}
	if err != nil {
		fail(w, 409, "has_history", "删除失败，学生可能已有实训记录，请使用停用")
		return
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "删除学生失败")
		return
	}
	ok(w, map[string]any{"id": id(r), "deleted": true})
}
