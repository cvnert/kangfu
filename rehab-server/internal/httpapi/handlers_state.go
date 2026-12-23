package httpapi

import (
	"fmt"
	"net/http"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
)

func (s *Server) syncTeacherState(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		Semesters   []map[string]any `json:"semesters"`
		Classes     []map[string]any `json:"classes"`
		Students    []map[string]any `json:"students"`
		RehabTypes  []map[string]any `json:"rehab_types"`
		Diseases    []map[string]any `json:"diseases"`
		Cases       []map[string]any `json:"cases"`
		Assignments []map[string]any `json:"assignments"`
		Dimensions  []map[string]any `json:"dimensions"`
		Grading     map[string]any   `json:"grading"`
	}
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "工作台数据格式错误")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "开启数据事务失败")
		return
	}
	defer func() { _ = tx.Rollback(ctx(r)) }()
	nowText := time.Now().UTC().Format(time.RFC3339)
	for _, item := range input.Semesters {
		idValue, name := text(item, "id"), text(item, "name")
		if idValue == "" || name == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO semesters(id,name,academic_year,term,is_active,is_archived,created_at,archived_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,academic_year=EXCLUDED.academic_year,term=EXCLUDED.term,is_active=EXCLUDED.is_active,is_archived=EXCLUDED.is_archived,archived_at=EXCLUDED.archived_at`, idValue, name, text(item, "academic_year"), text(item, "term"), boolInt(item, "is_active"), boolInt(item, "is_archived"), textDefault(item, "created_at", nowText), nullableText(item, "archived_at"))
		if err != nil {
			fail(w, 422, "database_error", "同步学期失败")
			return
		}
	}
	for _, item := range input.Classes {
		if text(item, "id") == "" || text(item, "semester_id") == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO classes(id,name,grade,major,teacher,semester_id,is_archived,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,grade=EXCLUDED.grade,major=EXCLUDED.major,teacher=EXCLUDED.teacher,semester_id=EXCLUDED.semester_id,is_archived=EXCLUDED.is_archived`, text(item, "id"), text(item, "name"), text(item, "grade"), text(item, "major"), text(item, "teacher"), text(item, "semester_id"), boolInt(item, "is_archived"), textDefault(item, "created_at", nowText))
		if err != nil {
			fail(w, 422, "database_error", "同步班级失败")
			return
		}
	}
	for _, item := range input.Students {
		studentID, sid := text(item, "id"), text(item, "sid")
		if studentID == "" || sid == "" || text(item, "class_id") == "" || text(item, "semester_id") == "" {
			continue
		}
		passwordHash := auth.HashPassword("123456")
		var existingHash string
		if tx.QueryRow(ctx(r), "SELECT password_hash FROM students WHERE id=$1", studentID).Scan(&existingHash) == nil && existingHash != "" {
			passwordHash = existingHash
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO students(id,sid,name,sex,class_id,semester_id,status,password_hash,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(id) DO UPDATE SET sid=EXCLUDED.sid,name=EXCLUDED.name,sex=EXCLUDED.sex,class_id=EXCLUDED.class_id,semester_id=EXCLUDED.semester_id,status=EXCLUDED.status`, studentID, sid, text(item, "name"), text(item, "gender"), text(item, "class_id"), text(item, "semester_id"), textDefault(item, "status", "active"), passwordHash, textDefault(item, "created_at", nowText))
		if err != nil {
			fail(w, 422, "database_error", "同步学生失败")
			return
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO users(id,username,password_hash,role,display_name,student_id,created_at) VALUES($1,$2,$3,'student',$4,$5,$6) ON CONFLICT(username) DO UPDATE SET display_name=EXCLUDED.display_name,student_id=EXCLUDED.student_id`, "usr_"+studentID, sid, passwordHash, text(item, "name"), studentID, textDefault(item, "created_at", nowText))
		if err != nil {
			fail(w, 422, "database_error", "同步学生账号失败")
			return
		}
	}
	for _, item := range input.RehabTypes {
		if text(item, "id") == "" || text(item, "name") == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO rehab_types(id,name,sort_order,enabled) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,sort_order=EXCLUDED.sort_order,enabled=EXCLUDED.enabled`, text(item, "id"), text(item, "name"), numberInt(item, "sort_order"), boolIntDefault(item, "enabled", true))
		if err != nil {
			fail(w, 422, "database_error", "同步康复类型失败")
			return
		}
	}
	for _, item := range input.Diseases {
		if text(item, "id") == "" || text(item, "rehab_type_id") == "" || text(item, "name") == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO diseases(id,rehab_type_id,name,sort_order) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO UPDATE SET rehab_type_id=EXCLUDED.rehab_type_id,name=EXCLUDED.name,sort_order=EXCLUDED.sort_order`, text(item, "id"), text(item, "rehab_type_id"), text(item, "name"), numberInt(item, "sort_order"))
		if err != nil {
			fail(w, 422, "database_error", "同步病种失败")
			return
		}
	}
	for _, item := range input.Cases {
		if text(item, "id") == "" || text(item, "rehab_type_id") == "" || text(item, "disease_id") == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO cases(id,title,rehab_type_id,disease_id,difficulty,source,status,patient_json,content_json,tags_json,created_by,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,rehab_type_id=EXCLUDED.rehab_type_id,disease_id=EXCLUDED.disease_id,difficulty=EXCLUDED.difficulty,source=EXCLUDED.source,status=EXCLUDED.status,patient_json=EXCLUDED.patient_json,content_json=EXCLUDED.content_json,tags_json=EXCLUDED.tags_json,updated_at=EXCLUDED.updated_at`, text(item, "id"), text(item, "title"), text(item, "rehab_type_id"), text(item, "disease_id"), textDefault(item, "difficulty", "基础"), textDefault(item, "source", "manual"), textDefault(item, "status", "draft"), store.JSON(item["patient"]), store.JSON(item["content"]), store.JSON(item["tags"]), fmt.Sprint(user["sub"]), textDefault(item, "created_at", nowText), textDefault(item, "updated_at", nowText))
		if err != nil {
			fail(w, 422, "database_error", "同步病例失败")
			return
		}
	}
	for _, item := range input.Assignments {
		if text(item, "id") == "" || text(item, "case_id") == "" || text(item, "semester_id") == "" {
			continue
		}
		var journeyVersion *string
		var boundCase, boundSemester, owner string
		if tx.QueryRow(ctx(r), "SELECT journey_version_id,case_id,semester_id,created_by FROM assignments WHERE id=$1", text(item, "id")).Scan(&journeyVersion, &boundCase, &boundSemester, &owner) == nil && journeyVersion != nil {
			if owner != fmt.Sprint(user["sub"]) && !auth.Role(user, "admin") {
				fail(w, 403, "forbidden", "只能修改自己下发的连续实训作业")
				return
			}
			if text(item, "case_id") != boundCase || text(item, "semester_id") != boundSemester || (text(item, "journey_version_id") != "" && text(item, "journey_version_id") != *journeyVersion) {
				fail(w, 422, "immutable_journey", "连续实训已绑定病例版本和学期，请另建作业使用新版本")
				return
			}
			if deadline := text(item, "deadline"); deadline != "" {
				if _, e := time.Parse(time.RFC3339, deadline); e != nil {
					fail(w, 422, "validation_error", "截止时间格式错误")
					return
				}
			}
			ids, valid := item["class_ids"].([]any)
			if !valid || len(ids) == 0 {
				fail(w, 422, "validation_error", "至少保留一个班级")
				return
			}
			for _, cid := range ids {
				var validClass bool
				if tx.QueryRow(ctx(r), "SELECT EXISTS(SELECT 1 FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1 AND c.semester_id=$2 AND c.is_archived=0 AND se.is_archived=0)", fmt.Sprint(cid), boundSemester).Scan(&validClass) != nil || !validClass {
					fail(w, 422, "validation_error", "请选择同一未归档学期的班级")
					return
				}
			}
		} else if text(item, "journey_version_id") != "" {
			fail(w, 422, "journey_required", "请通过布置作业入口创建连续实训")
			return
		}
		updated, updateErr := tx.Exec(ctx(r), `INSERT INTO assignments(id,title,case_id,semester_id,deadline,status,created_by,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(id) DO UPDATE SET title=EXCLUDED.title,case_id=EXCLUDED.case_id,semester_id=EXCLUDED.semester_id,deadline=EXCLUDED.deadline,status=EXCLUDED.status WHERE assignments.exam_minutes=0`, text(item, "id"), text(item, "title"), text(item, "case_id"), text(item, "semester_id"), nullableText(item, "deadline"), textDefault(item, "status", "ongoing"), fmt.Sprint(user["sub"]), textDefault(item, "created_at", nowText))
		err = updateErr
		if err != nil {
			fail(w, 422, "database_error", "同步作业失败")
			return
		}
		if updated.RowsAffected() == 0 {
			continue
		}
		_, _ = tx.Exec(ctx(r), "DELETE FROM assignment_classes WHERE assignment_id=$1", text(item, "id"))
		if ids, ok := item["class_ids"].([]any); ok {
			for _, rawID := range ids {
				_, err = tx.Exec(ctx(r), "INSERT INTO assignment_classes(assignment_id,class_id) VALUES($1,$2) ON CONFLICT DO NOTHING", text(item, "id"), fmt.Sprint(rawID))
				if err != nil {
					fail(w, 422, "database_error", "同步作业班级失败")
					return
				}
			}
		}
	}
	for _, item := range input.Dimensions {
		if text(item, "id") == "" || text(item, "module") == "" || text(item, "name") == "" {
			continue
		}
		_, err = tx.Exec(ctx(r), `INSERT INTO dimensions(id,module,name,max_score,sort_order,enabled) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO UPDATE SET module=EXCLUDED.module,name=EXCLUDED.name,max_score=EXCLUDED.max_score,sort_order=EXCLUDED.sort_order,enabled=EXCLUDED.enabled`, text(item, "id"), text(item, "module"), text(item, "name"), number(item, "max_score"), numberInt(item, "sort_order"), boolIntDefault(item, "enabled", true))
		if err != nil {
			fail(w, 422, "database_error", "同步评分维度失败")
			return
		}
	}
	if input.Grading != nil {
		_, err = tx.Exec(ctx(r), "INSERT INTO grading_rules(id,rules_json,updated_at) VALUES(1,$1,$2) ON CONFLICT(id) DO UPDATE SET rules_json=EXCLUDED.rules_json,updated_at=EXCLUDED.updated_at", store.JSON(input.Grading), nowText)
		if err != nil {
			fail(w, 422, "database_error", "同步评分规则失败")
			return
		}
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "提交工作台数据失败")
		return
	}
	ok(w, map[string]any{"synced": true})
}

func text(item map[string]any, key string) string {
	if v, ok := item[key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}
func textDefault(item map[string]any, key, fallback string) string {
	if value := text(item, key); value != "" {
		return value
	}
	return fallback
}
func nullableText(item map[string]any, key string) any {
	if value := text(item, key); value != "" && value != "<nil>" {
		return value
	}
	return nil
}
func boolInt(item map[string]any, key string) int {
	switch v := item[key].(type) {
	case bool:
		if v {
			return 1
		}
	case float64:
		if v == 1 {
			return 1
		}
	case int:
		if v == 1 {
			return 1
		}
	}
	return 0
}
func boolIntDefault(item map[string]any, key string, fallback bool) int {
	if _, ok := item[key]; !ok {
		if fallback {
			return 1
		}
		return 0
	}
	return boolInt(item, key)
}
func number(item map[string]any, key string) float64 {
	if v, ok := item[key].(float64); ok {
		return v
	}
	return 0
}
func numberInt(item map[string]any, key string) int { return int(number(item, key)) }
