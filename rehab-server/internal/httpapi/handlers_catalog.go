package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"rehab-platform/server/internal/auth"
)

func (s *Server) rehabTypes(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT id,name,sort_order,enabled FROM rehab_types WHERE enabled=1 ORDER BY sort_order,id")
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, name string
		var order, enabled int
		if err = rows.Scan(&id, &name, &order, &enabled); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "name": name, "sort_order": order, "enabled": enabled == 1})
	}
	ok(w, result)
}

func (s *Server) diseases(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	query := "SELECT id,rehab_type_id,name,sort_order FROM diseases"
	args := []any{}
	if value := r.URL.Query().Get("type_id"); value != "" {
		query += " WHERE rehab_type_id=$1"
		args = append(args, value)
	}
	query += " ORDER BY sort_order,name"
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, typeID, name string
		var order int
		if err = rows.Scan(&id, &typeID, &name, &order); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "rehab_type_id": typeID, "name": name, "sort_order": order})
	}
	ok(w, result)
}

func (s *Server) semesters(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT id,name,academic_year,term,is_active,is_archived,created_at,archived_at FROM semesters ORDER BY is_active DESC,created_at DESC")
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, name, year, term, created string
		var active, archived int
		var archivedAt *string
		if err = rows.Scan(&id, &name, &year, &term, &active, &archived, &created, &archivedAt); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "name": name, "academic_year": year, "term": term, "is_active": active == 1, "is_archived": archived == 1, "created_at": created, "archived_at": archivedAt})
	}
	ok(w, result)
}

func (s *Server) classes(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	pageNo, limit := page(r)
	semester := r.URL.Query().Get("semester_id")
	query := "SELECT c.id,c.name,c.grade,c.major,c.teacher,c.semester_id,c.is_archived,c.created_at,COUNT(st.id) FROM classes c LEFT JOIN students st ON st.class_id=c.id AND st.status='active'"
	args := []any{}
	if semester != "" {
		query += " WHERE c.semester_id=$1"
		args = append(args, semester)
	}
	query += " GROUP BY c.id ORDER BY c.created_at DESC LIMIT $" + strconv.Itoa(len(args)+1) + " OFFSET $" + strconv.Itoa(len(args)+2)
	args = append(args, limit, (pageNo-1)*limit)
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, name, grade, major, teacher, semesterID, created string
		var archived, count int
		if err = rows.Scan(&id, &name, &grade, &major, &teacher, &semesterID, &archived, &created, &count); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "name": name, "grade": grade, "major": major, "teacher": teacher, "semester_id": semesterID, "is_archived": archived == 1, "student_count": count, "created_at": created})
	}
	ok(w, map[string]any{"items": result, "meta": meta(pageNo, limit, len(result))})
}

func (s *Server) createClass(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input struct {
		Name       string `json:"name"`
		Grade      string `json:"grade"`
		Major      string `json:"major"`
		Teacher    string `json:"teacher"`
		SemesterID string `json:"semester_id"`
	}
	if body(r, &input) != nil || input.Name == "" || input.SemesterID == "" {
		fail(w, 422, "validation_error", "班级名称和学期不能为空")
		return
	}
	id := newID("class")
	_, err := s.store.DB.Exec(ctx(r), "INSERT INTO classes VALUES($1,$2,$3,$4,$5,$6,0,$7)", id, input.Name, input.Grade, input.Major, input.Teacher, input.SemesterID, now())
	if err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	ok(w, map[string]any{"id": id, "name": input.Name})
}

func (s *Server) students(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	pageNo, limit := page(r)
	args := []any{}
	clauses := []string{"1=1"}
	if value := r.URL.Query().Get("class_id"); value != "" {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf("st.class_id=$%d", len(args)))
	}
	if value := r.URL.Query().Get("keyword"); value != "" {
		args = append(args, "%"+value+"%", "%"+value+"%")
		clauses = append(clauses, fmt.Sprintf("(st.sid LIKE $%d OR st.name LIKE $%d)", len(args)-1, len(args)))
	}
	query := "SELECT st.id,st.sid,st.name,st.sex,st.class_id,st.semester_id,st.status,c.name FROM students st JOIN classes c ON c.id=st.class_id WHERE " + strings.Join(clauses, " AND ") + fmt.Sprintf(" ORDER BY st.sid LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, (pageNo-1)*limit)
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, sid, name, sex, classID, semesterID, status, className string
		if err = rows.Scan(&id, &sid, &name, &sex, &classID, &semesterID, &status, &className); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "sid": sid, "name": name, "sex": sex, "class_id": classID, "class_name": className, "semester_id": semesterID, "status": status})
	}
	ok(w, map[string]any{"items": result, "meta": meta(pageNo, limit, len(result))})
}

func (s *Server) createStudent(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input struct {
		SID      string `json:"sid"`
		Name     string `json:"name"`
		Sex      string `json:"sex"`
		ClassID  string `json:"class_id"`
		Password string `json:"password"`
	}
	if body(r, &input) != nil || input.SID == "" || input.Name == "" || input.ClassID == "" {
		fail(w, 422, "validation_error", "学号、姓名和班级不能为空")
		return
	}
	if input.Password == "" {
		input.Password = "123456"
	}
	if len([]rune(input.Password)) < 6 || len([]rune(input.Password)) > 200 || len([]rune(input.Name)) > 100 || len(input.SID) > 100 {
		fail(w, 422, "validation_error", "姓名、学号或密码长度无效")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "创建学生事务失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	var semesterID string
	var archived int
	if err := tx.QueryRow(ctx(r), "SELECT c.semester_id,GREATEST(c.is_archived,se.is_archived) FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1", input.ClassID).Scan(&semesterID, &archived); err != nil {
		fail(w, 404, "not_found", "班级不存在")
		return
	}
	if archived != 0 {
		fail(w, 409, "archived", "不能向归档班级添加学生")
		return
	}
	id, userID := newID("stu"), newID("usr")
	hash := auth.HashPassword(input.Password)
	_, err = tx.Exec(ctx(r), "INSERT INTO students(id,sid,name,sex,class_id,semester_id,status,password_hash,created_at) VALUES($1,$2,$3,$4,$5,$6,'active',$7,$8)", id, input.SID, input.Name, input.Sex, input.ClassID, semesterID, hash, now())
	if err == nil {
		_, err = tx.Exec(ctx(r), "INSERT INTO users VALUES($1,$2,$3,'student',$4,$5,$6)", userID, input.SID, hash, input.Name, id, now())
	}
	if err != nil {
		fail(w, 409, "duplicate", "学号或登录账号已存在，请核对名单")
		return
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存学生失败")
		return
	}
	ok(w, map[string]any{"id": id, "sid": input.SID, "name": input.Name})
}
