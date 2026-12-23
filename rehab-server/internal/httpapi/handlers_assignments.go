package httpapi

import (
	"fmt"
	"net/http"
	"rehab-platform/server/internal/auth"
	"strings"
	"time"
)

func (s *Server) assignments(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT a.id,a.title,a.case_id,a.semester_id,a.deadline,a.status,a.created_at,c.title,a.exam_minutes,a.journey_version_id FROM assignments a JOIN cases c ON c.id=a.case_id ORDER BY a.created_at DESC")
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, title, caseID, semesterID, status, created, caseTitle string
		var deadline, journeyVersion *string
		var examMinutes int
		if err = rows.Scan(&id, &title, &caseID, &semesterID, &deadline, &status, &created, &caseTitle, &examMinutes, &journeyVersion); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, map[string]any{"id": id, "title": title, "case_id": caseID, "case_title": caseTitle, "semester_id": semesterID, "deadline": deadline, "status": status, "created_at": created, "exam_minutes": examMinutes, "journey_version_id": journeyVersion})
	}
	ok(w, result)
}

func (s *Server) createAssignment(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		Title            string   `json:"title"`
		CaseID           string   `json:"case_id"`
		SemesterID       string   `json:"semester_id"`
		ClassIDs         []string `json:"class_ids"`
		Deadline         *string  `json:"deadline"`
		ExamMinutes      int      `json:"exam_minutes"`
		JourneyVersionID *string  `json:"journey_version_id"`
	}
	if body(r, &input) != nil || strings.TrimSpace(input.Title) == "" || input.CaseID == "" || len(input.ClassIDs) == 0 || len(input.ClassIDs) > 100 {
		fail(w, 422, "validation_error", "作业标题、病例和班级不能为空，单次最多下发 100 个班级")
		return
	}
	if input.ExamMinutes < 0 || input.ExamMinutes > 120 {
		fail(w, 422, "validation_error", "考站时长必须为 1–120 分钟")
		return
	}
	if input.ExamMinutes > 0 && input.Deadline != nil {
		deadline, err := time.Parse(time.RFC3339, *input.Deadline)
		if err != nil || !deadline.After(time.Now()) {
			fail(w, 422, "validation_error", "请选择有效的将来截止时间")
			return
		}
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "开启作业事务失败")
		return
	}
	defer tx.Rollback(ctx(r))
	var published string
	if tx.QueryRow(ctx(r), "SELECT status FROM cases WHERE id=$1", input.CaseID).Scan(&published) != nil || published != "published" {
		fail(w, 422, "case_unpublished", "请先发布病例")
		return
	}
	if input.JourneyVersionID != nil {
		var caseID, owner string
		if input.ExamMinutes != 0 || tx.QueryRow(ctx(r), "SELECT case_id,published_by FROM journey_versions WHERE id=$1", *input.JourneyVersionID).Scan(&caseID, &owner) != nil || caseID != input.CaseID || (owner != fmt.Sprint(user["sub"]) && !auth.Role(user, "admin")) {
			fail(w, 422, "invalid_journey_version", "请选择此病例已经审核发布的连续实训版本，连续实训不使用限时考站")
			return
		}
		if input.Deadline != nil {
			deadline, err := time.Parse(time.RFC3339, *input.Deadline)
			if err != nil || !deadline.After(time.Now()) {
				fail(w, 422, "validation_error", "请选择有效的将来截止时间")
				return
			}
		}
	}
	seen := map[string]bool{}
	for _, classID := range input.ClassIDs {
		var semesterID string
		var archived int
		err = tx.QueryRow(ctx(r), "SELECT c.semester_id,GREATEST(c.is_archived,se.is_archived) FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1", classID).Scan(&semesterID, &archived)
		if err != nil {
			fail(w, 422, "class_not_found", "所选班级不存在，本次未下发任何作业")
			return
		}
		if archived != 0 {
			fail(w, 409, "archived", "不能向已归档学期或班级下发作业")
			return
		}
		if input.SemesterID == "" {
			input.SemesterID = semesterID
		}
		if semesterID != input.SemesterID {
			fail(w, 422, "semester_mismatch", "所有班级必须属于所选学期")
			return
		}
		seen[classID] = true
	}
	aid := newID("assignment")
	_, err = tx.Exec(ctx(r), "INSERT INTO assignments(id,title,case_id,semester_id,deadline,status,created_by,created_at,exam_minutes,journey_version_id) VALUES($1,$2,$3,$4,$5,'ongoing',$6,$7,$8,$9)", aid, strings.TrimSpace(input.Title), input.CaseID, input.SemesterID, input.Deadline, fmt.Sprint(user["sub"]), now(), input.ExamMinutes, input.JourneyVersionID)
	if err == nil {
		for classID := range seen {
			_, err = tx.Exec(ctx(r), "INSERT INTO assignment_classes VALUES($1,$2)", aid, classID)
			if err != nil {
				break
			}
		}
	}
	if err != nil {
		fail(w, 422, "database_error", "作业保存失败，本次未下发任何作业")
		return
	}
	if err = notifyClasses(ctx(r), tx, input.ClassIDs, "assignment", "新作业 · "+strings.TrimSpace(input.Title), "老师布置了新的实训作业，请查看任务与截止时间。", "/student/cases?tab=assignments", aid); err != nil {
		fail(w, 500, "database_error", "保存作业通知失败")
		return
	}
	if err = tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "作业事务提交失败")
		return
	}
	ok(w, map[string]any{"id": aid, "status": "ongoing"})
}

func (s *Server) updateAssignment(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input map[string]any
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "请求体格式错误")
		return
	}
	var journey bool
	var owner string
	if s.store.DB.QueryRow(ctx(r), "SELECT journey_version_id IS NOT NULL,created_by FROM assignments WHERE id=$1", id(r)).Scan(&journey, &owner) == nil && journey {
		if owner != fmt.Sprint(user["sub"]) && !auth.Role(user, "admin") {
			fail(w, 403, "forbidden", "只能修改自己下发的连续实训作业")
			return
		}
		if raw, exists := input["deadline"]; exists && raw != nil {
			deadline, valid := raw.(string)
			if _, err := time.Parse(time.RFC3339, deadline); !valid || err != nil {
				fail(w, 422, "validation_error", "截止时间格式错误")
				return
			}
		}
		if status, exists := input["status"]; exists && status != "ongoing" && status != "closed" {
			fail(w, 422, "validation_error", "作业状态无效")
			return
		}
	}
	sets, args := []string{}, []any{}
	for _, key := range []string{"title", "deadline", "status"} {
		if value, exists := input[key]; exists {
			if key == "title" {
				title, valid := value.(string)
				if !valid || strings.TrimSpace(title) == "" {
					fail(w, 422, "validation_error", "作业名称不能为空")
					return
				}
				value = strings.TrimSpace(title)
			}
			sets = append(sets, key+"=$"+fmt.Sprint(len(args)+1))
			args = append(args, value)
		}
	}
	if len(sets) == 0 {
		fail(w, 422, "empty_update", "没有可更新字段")
		return
	}
	args = append(args, id(r))
	query := "UPDATE assignments SET " + strings.Join(sets, ",") + " WHERE id=$" + fmt.Sprint(len(args))
	if _, changed := input["deadline"]; changed || input["status"] == "ongoing" {
		query += " AND exam_minutes=0"
	}
	result, err := s.store.DB.Exec(ctx(r), query, args...)
	if err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	if result.RowsAffected() == 0 {
		fail(w, 409, "assignment_update_unavailable", "作业不存在，或考站下发后不支持修改截止时间及重新开启")
		return
	}
	ok(w, map[string]any{"id": id(r), "updated": true})
}
func (s *Server) closeAssignment(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var journey bool
	var owner string
	if s.store.DB.QueryRow(ctx(r), "SELECT journey_version_id IS NOT NULL,created_by FROM assignments WHERE id=$1", id(r)).Scan(&journey, &owner) == nil && journey && owner != fmt.Sprint(user["sub"]) && !auth.Role(user, "admin") {
		fail(w, 403, "forbidden", "只能结束自己下发的连续实训作业")
		return
	}

	if _, err := s.store.DB.Exec(ctx(r), "UPDATE assignments SET status='closed' WHERE id=$1", id(r)); err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	ok(w, map[string]any{"id": id(r), "status": "closed"})
}

func (s *Server) assignmentClasses(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT c.id,c.name,COUNT(DISTINCT st.id),COUNT(DISTINCT sub.student_id) FROM assignment_classes ac JOIN classes c ON c.id=ac.class_id LEFT JOIN students st ON st.class_id=c.id AND st.status='active' LEFT JOIN submissions sub ON sub.assignment_id=ac.assignment_id AND sub.student_id=st.id WHERE ac.assignment_id=$1 GROUP BY c.id,c.name", id(r))
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var classID, name string
		var students, submitted int
		_ = rows.Scan(&classID, &name, &students, &submitted)
		result = append(result, map[string]any{"id": classID, "name": name, "student_count": students, "submitted_students": submitted})
	}
	ok(w, result)
}
func (s *Server) assignmentStudents(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT st.id,st.sid,st.name,COUNT(sub.id),MAX(sub.submitted_at) FROM students st LEFT JOIN submissions sub ON sub.assignment_id=$1 AND sub.student_id=st.id WHERE st.class_id=$2 GROUP BY st.id,st.sid,st.name ORDER BY st.sid", id(r), r.PathValue("classID"))
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var studentID, sid, name string
		var count int
		var last *string
		_ = rows.Scan(&studentID, &sid, &name, &count, &last)
		result = append(result, map[string]any{"id": studentID, "sid": sid, "name": name, "submission_count": count, "last_submitted_at": last})
	}
	ok(w, result)
}
