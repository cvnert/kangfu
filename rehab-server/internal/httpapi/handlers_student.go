package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"rehab-platform/server/internal/auth"
)

// Keep the teacher's answer key out of student responses and simulated dialogue.
func removeTeacherNotes(content any) {
	if fields, ok := content.(map[string]any); ok {
		for _, key := range []string{"focus", "inquiryPoints", "referenceAnswer", "scoringPoints", "checklist", "educationGoals"} {
			delete(fields, key)
		}
	}
}

func (s *Server) studentCases(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	query := "SELECT c.id,c.title,c.rehab_type_id,c.disease_id,c.difficulty,c.patient_json,c.content_json,c.tags_json,COALESCE(rt.name,'') FROM cases c LEFT JOIN rehab_types rt ON rt.id=c.rehab_type_id WHERE c.status='published'"
	args := []any{}
	if value := r.URL.Query().Get("rehab_type_id"); value != "" {
		args = append(args, value)
		query += " AND c.rehab_type_id=$1"
	}
	if value := r.URL.Query().Get("disease_id"); value != "" {
		args = append(args, value)
		query += " AND c.disease_id=$" + fmt.Sprint(len(args))
	}
	query += " ORDER BY updated_at DESC"
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, title, typeID, diseaseID, difficulty, patient, content, tags, typeName string
		_ = rows.Scan(&id, &title, &typeID, &diseaseID, &difficulty, &patient, &content, &tags, &typeName)
		var p, c, t any
		_ = json.Unmarshal([]byte(patient), &p)
		_ = json.Unmarshal([]byte(content), &c)
		removeTeacherNotes(c)
		if fields, ok := c.(map[string]any); ok {
			delete(fields, "disclosures")
			delete(fields, "familyFacts")
			publicExercises(fields)
		}
		_ = json.Unmarshal([]byte(tags), &t)
		result = append(result, map[string]any{"id": id, "title": title, "rehab_type_id": typeID, "rehab_type": typeName, "disease_id": diseaseID, "difficulty": difficulty, "patient": normalizePatient(p), "content": c, "tags": t})
	}
	ok(w, result)
}
func (s *Server) studentAssignments(w http.ResponseWriter, r *http.Request, user map[string]any) {
	studentID := auth.StudentID(user)
	var classID string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT class_id FROM students WHERE id=$1", studentID).Scan(&classID); err != nil {
		fail(w, 422, "student_not_found", "学生档案不存在")
		return
	}
	rows, err := s.store.DB.Query(ctx(r), `SELECT a.id,a.title,a.case_id,c.title,a.deadline,a.status,a.exam_minutes,EXISTS(SELECT 1 FROM inquiry_sessions WHERE exam_assignment_id=a.id AND student_id=$2),a.journey_version_id,COALESCE((SELECT stage FROM journey_instances WHERE assignment_id=a.id AND student_id=$2),'not_started') FROM assignments a JOIN assignment_classes ac ON ac.assignment_id=a.id JOIN cases c ON c.id=a.case_id WHERE ac.class_id=$1 AND ($3 OR a.exam_minutes=0) ORDER BY a.created_at DESC`, classID, studentID, r.URL.Query().Get("include_exams") == "1")
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, title, caseID, caseTitle, status string
		var deadline, journeyVersion *string
		var journeyStage string
		var examMinutes int
		var examStarted bool
		if err := rows.Scan(&id, &title, &caseID, &caseTitle, &deadline, &status, &examMinutes, &examStarted, &journeyVersion, &journeyStage); err != nil {
			fail(w, 500, "database_error", "读取作业失败")
			return
		}
		result = append(result, map[string]any{"id": id, "title": title, "case_id": caseID, "case_title": caseTitle, "deadline": deadline, "status": status, "exam_minutes": examMinutes, "exam_started": examStarted, "journey_version_id": journeyVersion, "journey_stage": journeyStage})
	}
	ok(w, result)
}
func (s *Server) studentSubmissions(w http.ResponseWriter, r *http.Request, user map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT id,assignment_id,case_id,module,payload_json,dimensions_json,suggestions_json,ai_score,teacher_score,elapsed_seconds,submitted_at FROM submissions WHERE student_id=$1 ORDER BY submitted_at DESC", auth.StudentID(user))
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, caseID, module, payload, dimensions, suggestions, submitted string
		var assignment *string
		var ai, teacher *float64
		var elapsed int
		_ = rows.Scan(&id, &assignment, &caseID, &module, &payload, &dimensions, &suggestions, &ai, &teacher, &elapsed, &submitted)
		score := ai
		if teacher != nil {
			score = teacher
		}
		var payloadData, dimensionsData, suggestionsData any
		_ = json.Unmarshal([]byte(payload), &payloadData)
		_ = json.Unmarshal([]byte(dimensions), &dimensionsData)
		_ = json.Unmarshal([]byte(suggestions), &suggestionsData)
		result = append(result, map[string]any{"id": id, "assignment_id": assignment, "case_id": caseID, "module": module, "payload": payloadData, "dimensions": dimensionsData, "suggestions": suggestionsData, "score": score, "ai_score": ai, "teacher_score": teacher, "elapsed_seconds": elapsed, "submitted_at": submitted})
	}
	ok(w, result)
}
