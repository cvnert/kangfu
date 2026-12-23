package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rehab-platform/server/internal/auth"
)

type bootstrapRows interface{ Scan(dest ...any) error }

func scanAny(rows bootstrapRows, key string) ([]any, error) {
	counts := map[string]int{"semesters": 8, "classes": 8, "students": 9, "rehab_types": 4, "diseases": 4}
	values := make([]any, counts[key])
	dest := make([]any, len(values))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	return values, nil
}

// teacherBootstrap returns the complete teacher workspace snapshot in one request.
// The browser data layer uses this as its only source of truth; localStorage is only a cache.
func (s *Server) teacherBootstrap(w http.ResponseWriter, r *http.Request, user map[string]any) {
	result := map[string]any{}
	queries := []struct {
		key    string
		sql    string
		mapRow func([]any) map[string]any
	}{
		{"semesters", "SELECT id,name,academic_year,term,is_active,is_archived,created_at,archived_at FROM semesters ORDER BY is_active DESC,created_at DESC", func(v []any) map[string]any {
			return map[string]any{"id": v[0], "name": v[1], "academic_year": v[2], "term": v[3], "is_active": v[4], "is_archived": v[5], "created_at": v[6], "archived_at": v[7]}
		}},
		{"classes", "SELECT id,name,grade,major,teacher,semester_id,is_archived,created_at FROM classes ORDER BY created_at DESC", func(v []any) map[string]any {
			return map[string]any{"id": v[0], "name": v[1], "grade": v[2], "major": v[3], "teacher": v[4], "semester_id": v[5], "is_archived": v[6], "created_at": v[7]}
		}},
		{"students", "SELECT id,sid,name,sex,class_id,semester_id,status,created_at,last_login_at FROM students ORDER BY sid", func(v []any) map[string]any {
			return map[string]any{"id": v[0], "sid": v[1], "name": v[2], "sex": v[3], "class_id": v[4], "semester_id": v[5], "status": v[6], "created_at": v[7], "last_login_at": v[8]}
		}},
		{"rehab_types", "SELECT id,name,sort_order,enabled FROM rehab_types ORDER BY sort_order,id", func(v []any) map[string]any {
			return map[string]any{"id": v[0], "name": v[1], "sort_order": v[2], "enabled": v[3]}
		}},
		{"diseases", "SELECT id,rehab_type_id,name,sort_order FROM diseases ORDER BY sort_order,name", func(v []any) map[string]any {
			return map[string]any{"id": v[0], "rehab_type_id": v[1], "name": v[2], "sort_order": v[3]}
		}},
	}
	for _, q := range queries {
		rows, err := s.store.DB.Query(ctx(r), q.sql)
		if err != nil {
			fail(w, 500, "database_error", "读取教师工作台数据失败")
			return
		}
		items := []any{}
		for rows.Next() {
			values, err := scanAny(rows, q.key)
			if err != nil {
				rows.Close()
				fail(w, 500, "database_error", "读取教师工作台数据失败")
				return
			}
			items = append(items, q.mapRow(values))
		}
		rows.Close()
		result[q.key] = items
	}

	rows, err := s.store.DB.Query(ctx(r), "SELECT id,title,rehab_type_id,disease_id,difficulty,source,status,patient_json,content_json,tags_json,created_by,created_at,updated_at FROM cases ORDER BY updated_at DESC")
	if err != nil {
		fail(w, 500, "database_error", "读取病例失败")
		return
	}
	cases := []any{}
	for rows.Next() {
		var cid, title, typeID, diseaseID, difficulty, source, status, patient, content, tags, createdBy, created, updated string
		if err := rows.Scan(&cid, &title, &typeID, &diseaseID, &difficulty, &source, &status, &patient, &content, &tags, &createdBy, &created, &updated); err != nil {
			rows.Close()
			fail(w, 500, "database_error", "读取病例失败")
			return
		}
		item := caseMap(cid, title, typeID, diseaseID, difficulty, source, status, patient, content, tags, created, updated)
		item["created_by"] = createdBy
		cases = append(cases, item)
	}
	rows.Close()
	result["cases"] = cases

	rows, err = s.store.DB.Query(ctx(r), "SELECT id,title,case_id,semester_id,deadline,status,created_by,created_at,exam_minutes,journey_version_id FROM assignments WHERE journey_version_id IS NULL OR created_by=$1 OR $2 ORDER BY created_at DESC", fmt.Sprint(user["sub"]), auth.Role(user, "admin"))
	if err != nil {
		fail(w, 500, "database_error", "读取作业失败")
		return
	}
	assignments := []any{}
	for rows.Next() {
		var aid, title, caseID, semesterID, status, createdBy, created string
		var deadline, journeyVersion *string
		var examMinutes int
		if err := rows.Scan(&aid, &title, &caseID, &semesterID, &deadline, &status, &createdBy, &created, &examMinutes, &journeyVersion); err != nil {
			rows.Close()
			fail(w, 500, "database_error", "读取作业失败")
			return
		}
		classRows, classErr := s.store.DB.Query(ctx(r), "SELECT class_id FROM assignment_classes WHERE assignment_id=$1 ORDER BY class_id", aid)
		if classErr != nil {
			rows.Close()
			fail(w, 500, "database_error", "读取作业班级失败")
			return
		}
		classIDs := []string{}
		for classRows.Next() {
			var classID string
			if classRows.Scan(&classID) == nil {
				classIDs = append(classIDs, classID)
			}
		}
		classRows.Close()
		assignments = append(assignments, map[string]any{"id": aid, "title": title, "case_id": caseID, "semester_id": semesterID, "deadline": deadline, "status": status, "class_ids": classIDs, "created_by": createdBy, "created_at": created, "exam_minutes": examMinutes, "journey_version_id": journeyVersion})
	}
	rows.Close()
	result["assignments"] = assignments

	rows, err = s.store.DB.Query(ctx(r), "SELECT id,module,name,max_score,sort_order,enabled FROM dimensions WHERE enabled=1 ORDER BY module,sort_order")
	if err != nil {
		fail(w, 500, "database_error", "读取评分维度失败")
		return
	}
	dimensions := []any{}
	for rows.Next() {
		var did, module, name string
		var max float64
		var order, enabled int
		if rows.Scan(&did, &module, &name, &max, &order, &enabled) == nil {
			dimensions = append(dimensions, map[string]any{"id": did, "module": module, "name": name, "max_score": max, "sort_order": order, "enabled": enabled == 1})
		}
	}
	rows.Close()
	result["dimensions"] = dimensions

	rows, err = s.store.DB.Query(ctx(r), "SELECT id,assignment_id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,teacher_score,elapsed_seconds,status,submitted_at FROM submissions WHERE journey_instance_id IS NULL OR $2 OR assignment_id IN(SELECT id FROM assignments WHERE created_by=$1) ORDER BY submitted_at DESC", fmt.Sprint(user["sub"]), auth.Role(user, "admin"))
	if err != nil {
		fail(w, 500, "database_error", "读取提交记录失败")
		return
	}
	submissions := []any{}
	for rows.Next() {
		var sid, caseID, studentID, module, payload, dims, suggestions, status, submitted string
		var assignmentID *string
		var ai, teacher *float64
		var elapsed int
		if rows.Scan(&sid, &assignmentID, &caseID, &studentID, &module, &payload, &dims, &suggestions, &ai, &teacher, &elapsed, &status, &submitted) != nil {
			continue
		}
		var p, d, g any
		_ = json.Unmarshal([]byte(payload), &p)
		_ = json.Unmarshal([]byte(dims), &d)
		_ = json.Unmarshal([]byte(suggestions), &g)
		submissions = append(submissions, map[string]any{"id": sid, "assignment_id": assignmentID, "case_id": caseID, "student_id": studentID, "module": module, "payload": p, "dimensions": d, "suggestions": g, "ai_score": ai, "teacher_score": teacher, "score": effectiveScore(ai, teacher), "elapsed_seconds": elapsed, "status": status, "submitted_at": submitted})
	}
	rows.Close()
	result["submissions"] = submissions

	var rules string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT rules_json FROM grading_rules WHERE id=1").Scan(&rules); err == nil {
		var parsed any
		_ = json.Unmarshal([]byte(rules), &parsed)
		result["grading"] = parsed
	}
	ok(w, result)
}

func effectiveScore(ai, teacher *float64) *float64 {
	if teacher != nil {
		return teacher
	}
	return ai
}
