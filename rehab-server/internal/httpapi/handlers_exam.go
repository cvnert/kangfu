package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"rehab-platform/server/internal/auth"
)

const examTimeFormat = "2006-01-02T15:04:05.000000000Z"

type examAssignment struct {
	caseID, status string
	deadline       *string
	minutes        int
	published      bool
}

func examDeadline(start time.Time, minutes int, deadline *string) time.Time {
	end := start.Add(time.Duration(minutes) * time.Minute)
	if deadline != nil {
		if cutoff, err := time.Parse(time.RFC3339, *deadline); err == nil && cutoff.Before(end) {
			end = cutoff
		}
	}
	return end
}

func (exam examAssignment) open(at time.Time) bool {
	return exam.status == "ongoing" && exam.published && examDeadline(at, exam.minutes, exam.deadline).After(at)
}

func (s *Server) loadExam(w http.ResponseWriter, r *http.Request, studentID string) (examAssignment, bool) {
	var exam examAssignment
	err := s.store.DB.QueryRow(ctx(r), `SELECT a.case_id,a.status,a.deadline,a.exam_minutes,c.status='published'
		FROM assignments a JOIN cases c ON c.id=a.case_id
		WHERE a.id=$1 AND a.exam_minutes>0 AND EXISTS(
			SELECT 1 FROM assignment_classes ac JOIN students st ON st.class_id=ac.class_id
			WHERE ac.assignment_id=a.id AND st.id=$2)`, id(r), studentID).
		Scan(&exam.caseID, &exam.status, &exam.deadline, &exam.minutes, &exam.published)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not_found", "该考站不存在或未分配给你")
	} else if err != nil {
		fail(w, 500, "database_error", "读取考站失败")
	}
	return exam, err == nil
}

func (s *Server) examAttempt(w http.ResponseWriter, r *http.Request, user map[string]any) {
	s.handleExamAttempt(w, r, auth.StudentID(user), false)
}

func (s *Server) startExam(w http.ResponseWriter, r *http.Request, user map[string]any) {
	s.handleExamAttempt(w, r, auth.StudentID(user), true)
}

func (s *Server) handleExamAttempt(w http.ResponseWriter, r *http.Request, studentID string, start bool) {
	exam, valid := s.loadExam(w, r, studentID)
	if !valid {
		return
	}
	at := time.Now().UTC()
	assignmentID := id(r)
	if start && exam.open(at) {
		_, err := s.store.DB.Exec(ctx(r), `INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at,exam_assignment_id,exam_expires_at)
			SELECT $1,$2,$3,'active',$4,$5,$6 FROM assignments WHERE id=$5 AND status='ongoing'
			ON CONFLICT (exam_assignment_id,student_id) WHERE exam_assignment_id IS NOT NULL DO NOTHING`,
			newID("inquiry"), exam.caseID, studentID, at.Format(time.RFC3339Nano), assignmentID, examDeadline(at, exam.minutes, exam.deadline))
		if err != nil {
			fail(w, 500, "database_error", "开启考站失败，请重试")
			return
		}
	}
	var sessionID, started string
	var expires time.Time
	var handed *time.Time
	var submissionID *string
	err := s.store.DB.QueryRow(ctx(r), `SELECT i.id,i.started_at,i.exam_expires_at,i.exam_handed_at,sub.id
		FROM inquiry_sessions i LEFT JOIN submissions sub ON sub.inquiry_session_id=i.id
		WHERE i.exam_assignment_id=$1 AND i.student_id=$2`, assignmentID, studentID).
		Scan(&sessionID, &started, &expires, &handed, &submissionID)
	at = time.Now().UTC()
	if errors.Is(err, pgx.ErrNoRows) {
		state := "ready"
		if !exam.open(at) {
			state = "closed"
		}
		ok(w, map[string]any{"state": state, "server_time": at})
		return
	}
	if err != nil {
		fail(w, 500, "database_error", "恢复考站失败，请重试")
		return
	}
	state := "active"
	switch {
	case submissionID != nil:
		state = "submitted"
	case handed != nil:
		state = "handed"
	case !expires.After(at) || !exam.open(at):
		state = "expired"
	}
	ok(w, map[string]any{"state": state, "session_id": sessionID, "started_at": started,
		"expires_at": expires, "server_time": at, "submission_id": submissionID})
}
