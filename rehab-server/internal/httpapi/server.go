package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/config"
	"rehab-platform/server/internal/store"
)

type Server struct {
	cfg           config.Config
	store         *store.Store
	mux           *http.ServeMux
	coverageLocks sync.Map
	inquiryBusy   sync.Map
	educationBusy sync.Map
	trainingBusy  sync.Map
	revisionBusy  sync.Map
	trainingSlots chan struct{}
}

func New(cfg config.Config, db *store.Store) *Server {
	s := &Server{cfg: cfg, store: db, mux: http.NewServeMux(), trainingSlots: make(chan struct{}, 4)}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.cors(s.mux) }
func (s *Server) routes() {
	s.mux.HandleFunc("GET /v1/teacher/journey-example", s.require("teacher", "admin", s.journeyExample))
	s.mux.HandleFunc("GET /v1/teacher/cases/{id}/journey", s.require("teacher", "admin", s.journeyTemplate))
	s.mux.HandleFunc("PUT /v1/teacher/cases/{id}/journey", s.require("teacher", "admin", s.journeyTemplate))
	s.mux.HandleFunc("POST /v1/teacher/cases/{id}/journey/publish", s.require("teacher", "admin", s.publishJourney))
	s.mux.HandleFunc("POST /v1/teacher/cases/{id}/journey/generate", s.require("teacher", "admin", s.generateJourney))
	s.mux.HandleFunc("GET /v1/teacher/assignments/{id}/journeys", s.require("teacher", "admin", s.assignmentJourneys))
	s.mux.HandleFunc("GET /v1/teacher/journeys/{id}", s.require("teacher", "admin", s.getJourney))
	s.mux.HandleFunc("POST /v1/teacher/journeys/{id}/review", s.require("teacher", "admin", s.reviewJourney))
	s.mux.HandleFunc("POST /v1/student/journeys", s.require("student", s.startJourney))
	s.mux.HandleFunc("GET /v1/student/journeys/{id}", s.require("student", s.getJourney))
	s.mux.HandleFunc("POST /v1/student/journeys/{id}/commands", s.require("student", s.commandJourney))

	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("GET /v1/notifications", s.require("student", "teacher", "admin", s.notifications))
	s.mux.HandleFunc("POST /v1/notifications/{id}/read", s.require("student", "teacher", "admin", s.readNotification))
	s.mux.HandleFunc("GET /v1/teacher/announcements", s.require("teacher", "admin", s.announcements))
	s.mux.HandleFunc("POST /v1/teacher/announcements", s.require("teacher", "admin", s.createAnnouncement))
	s.mux.HandleFunc("GET /v1/revisions", s.require("student", "teacher", "admin", s.revisions))
	s.mux.HandleFunc("POST /v1/teacher/submissions/{id}/revision", s.require("teacher", "admin", s.requestRevision))
	s.mux.HandleFunc("POST /v1/student/training/records", s.require("student", s.generateTrainingQuestion))
	s.mux.HandleFunc("GET /v1/student/training/records", s.require("student", s.trainingRecords))
	s.mux.HandleFunc("GET /v1/student/training/records/{id}", s.require("student", s.trainingRecord))
	s.mux.HandleFunc("PATCH /v1/student/training/records/{id}", s.require("student", s.updateTraining))
	s.mux.HandleFunc("POST /v1/student/training/records/{id}/attempts", s.require("student", s.answerTraining))

	s.mux.HandleFunc("POST /v1/auth/login", s.login)
	s.mux.HandleFunc("POST /v1/teacher/auth/login", s.login)
	s.mux.HandleFunc("GET /v1/auth/me", s.me)
	s.mux.HandleFunc("GET /v1/teacher/me", s.me)
	s.mux.HandleFunc("GET /v1/teacher/bootstrap", s.require("teacher", "admin", s.teacherBootstrap))
	s.mux.HandleFunc("PUT /v1/teacher/state", s.require("teacher", "admin", s.syncTeacherState))
	s.mux.HandleFunc("DELETE /v1/teacher/catalog/{kind}/{id}", s.require("teacher", "admin", s.deleteCatalogItem))
	s.mux.HandleFunc("POST /v1/auth/logout", s.logout)
	s.mux.HandleFunc("POST /v1/teacher/auth/logout", s.logout)
	s.mux.HandleFunc("GET /v1/teacher/rehab-types", s.require("teacher", "admin", s.rehabTypes))
	s.mux.HandleFunc("GET /v1/teacher/diseases", s.require("teacher", "admin", s.diseases))
	s.mux.HandleFunc("GET /v1/teacher/semesters", s.require("teacher", "admin", s.semesters))
	s.mux.HandleFunc("GET /v1/teacher/classes", s.require("teacher", "admin", s.classes))
	s.mux.HandleFunc("POST /v1/teacher/classes", s.require("teacher", "admin", s.createClass))
	s.mux.HandleFunc("GET /v1/teacher/students", s.require("teacher", "admin", s.students))
	s.mux.HandleFunc("POST /v1/teacher/students", s.require("teacher", "admin", s.createStudent))
	s.mux.HandleFunc("PATCH /v1/teacher/students/{id}", s.require("teacher", "admin", s.updateStudent))
	s.mux.HandleFunc("DELETE /v1/teacher/students/{id}", s.require("teacher", "admin", s.deleteStudent))
	s.mux.HandleFunc("POST /v1/student/submissions/{id}/defense", s.require("student", s.defense))
	s.mux.HandleFunc("POST /v1/student/notes/check", s.require("student", s.studyHelp))
	s.mux.HandleFunc("POST /v1/teacher/gaps/suggest", s.require("teacher", "admin", s.studyHelp))
	s.mux.HandleFunc("POST /v1/teacher/submissions/{id}/comment", s.require("teacher", "admin", s.comment))
	s.mux.HandleFunc("POST /v1/student/submissions/{id}/comment", s.require("student", s.comment))
	s.mux.HandleFunc("POST /v1/student/coach", s.require("student", s.coach))
	s.mux.HandleFunc("GET /v1/teacher/gaps", s.require("teacher", "admin", s.gaps))
	s.mux.HandleFunc("POST /v1/teacher/preview", s.require("teacher", "admin", s.previewCase))
	s.mux.HandleFunc("GET /v1/teacher/cases", s.require("teacher", "admin", s.cases))
	s.mux.HandleFunc("POST /v1/teacher/cases", s.require("teacher", "admin", s.createCase))
	s.mux.HandleFunc("PUT /v1/teacher/cases/{id}", s.require("teacher", "admin", s.updateCase))
	s.mux.HandleFunc("POST /v1/teacher/cases/publish", s.require("teacher", "admin", s.publishCases))
	s.mux.HandleFunc("POST /v1/teacher/cases/ai-generate", s.require("teacher", "admin", s.generateCases))
	s.mux.HandleFunc("GET /v1/teacher/assignments", s.require("teacher", "admin", s.assignments))
	s.mux.HandleFunc("POST /v1/teacher/assignments", s.require("teacher", "admin", s.createAssignment))
	s.mux.HandleFunc("PATCH /v1/teacher/assignments/{id}", s.require("teacher", "admin", s.updateAssignment))
	s.mux.HandleFunc("POST /v1/teacher/assignments/{id}/close", s.require("teacher", "admin", s.closeAssignment))
	s.mux.HandleFunc("GET /v1/teacher/assignments/{id}/classes", s.require("teacher", "admin", s.assignmentClasses))
	s.mux.HandleFunc("GET /v1/teacher/assignments/{id}/classes/{classID}/students", s.require("teacher", "admin", s.assignmentStudents))
	s.mux.HandleFunc("GET /v1/teacher/submissions", s.require("teacher", "admin", s.submissions))
	s.mux.HandleFunc("GET /v1/teacher/submissions/{id}", s.require("teacher", "admin", s.submission))
	s.mux.HandleFunc("POST /v1/teacher/submissions/{id}/adjust", s.require("teacher", "admin", s.adjustSubmission))
	s.mux.HandleFunc("POST /v1/teacher/submissions/{id}/coverage", s.require("teacher", "admin", s.analyzeSubmissionCoverage))
	s.mux.HandleFunc("GET /v1/teacher/dimensions", s.require("teacher", "admin", s.dimensions))
	s.mux.HandleFunc("POST /v1/teacher/dimensions", s.require("teacher", "admin", s.createDimension))
	s.mux.HandleFunc("GET /v1/teacher/grading-rules", s.require("teacher", "admin", s.gradingRules))
	s.mux.HandleFunc("PUT /v1/teacher/grading-rules", s.require("teacher", "admin", s.updateGradingRules))
	s.mux.HandleFunc("GET /v1/teacher/analysis", s.require("teacher", "admin", s.analysis))
	s.mux.HandleFunc("GET /v1/teacher/growth", s.require("teacher", "admin", s.growth))
	s.mux.HandleFunc("GET /v1/student/cases", s.require("student", s.studentCases))
	s.mux.HandleFunc("GET /v1/student/assignments", s.require("student", s.studentAssignments))
	s.mux.HandleFunc("GET /v1/student/assignments/{id}/exam-attempt", s.require("student", s.examAttempt))
	s.mux.HandleFunc("POST /v1/student/assignments/{id}/exam-attempt", s.require("student", s.startExam))
	s.mux.HandleFunc("GET /v1/student/submissions", s.require("student", s.studentSubmissions))
	s.mux.HandleFunc("POST /v1/student/training/questions", s.require("student", s.generateTrainingQuestion))
	s.mux.HandleFunc("GET /v1/student/inquiry/sessions/{id}", s.require("student", s.inquiryHistory))
	s.mux.HandleFunc("POST /v1/student/inquiry/rehearse", s.require("student", s.rehearse))
	s.mux.HandleFunc("POST /v1/student/inquiry/sessions", s.require("student", s.startInquiry))
	s.mux.HandleFunc("POST /v1/student/education/sessions", s.require("student", s.educationSession))
	s.mux.HandleFunc("POST /v1/student/education/messages", s.require("student", s.educationMessage))
	s.mux.HandleFunc("POST /v1/student/inquiry/messages", s.require("student", s.inquiryMessage))
	s.mux.HandleFunc("POST /v1/student/inquiry/sessions/{id}/finish", s.require("student", s.finishInquiry))
	s.mux.HandleFunc("POST /v1/submissions", s.require("student", s.createSubmission))
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := origin == "" || origin == "null"
		for _, item := range s.cfg.CORSOrigins {
			if item == origin {
				allowed = true
			}
		}
		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string]any{"data": map[string]any{"status": "ok", "service": "rehab-server-go"}})
}
func write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func ok(w http.ResponseWriter, data any) { write(w, 200, map[string]any{"data": data}) }
func fail(w http.ResponseWriter, status int, code, message string) {
	write(w, status, map[string]any{"error": map[string]any{"code": code, "message": message}})
}
func body(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct{ Username, Password string }
	if body(r, &input) != nil || input.Username == "" || input.Password == "" {
		fail(w, 422, "validation_error", "账号和密码不能为空")
		return
	}
	var id, username, hash, role, name string
	var studentID *string
	err := s.store.DB.QueryRow(r.Context(), "SELECT id,username,password_hash,role,display_name,student_id FROM users WHERE username=$1", input.Username).Scan(&id, &username, &hash, &role, &name, &studentID)
	if err != nil || !auth.VerifyPassword(input.Password, hash) {
		fail(w, 401, "invalid_credentials", "账号或密码错误")
		return
	}
	user := auth.User{ID: id, Username: username, Role: role, DisplayName: name, StudentID: studentID}
	if role == "student" && studentID != nil && *studentID != "" {
		var status string
		if err := s.store.DB.QueryRow(r.Context(), "SELECT status FROM students WHERE id=$1", *studentID).Scan(&status); err != nil || status != "active" {
			fail(w, 403, "account_disabled", "学生账号已停用或不存在，请联系教师")
			return
		}
		if _, updateErr := s.store.DB.Exec(r.Context(), "UPDATE students SET last_login_at=$1 WHERE id=$2", time.Now().UTC().Format(time.RFC3339), *studentID); updateErr != nil {
			fail(w, 500, "database_error", "更新最近登录时间失败")
			return
		}
	}
	ok(w, map[string]any{"access_token": auth.IssueToken(s.cfg.TokenSecret, user, 8*time.Hour), "token_type": "bearer", "user": user})
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	payload, okAuth := s.user(r)
	if !okAuth {
		fail(w, 401, "missing_token", "请先登录")
		return
	}
	if !s.activeAccount(r, payload) {
		fail(w, 403, "account_disabled", "学生账号已停用或不存在，请联系教师")
		return
	}
	ok(w, payload)
}
func (s *Server) logout(w http.ResponseWriter, _ *http.Request) {
	ok(w, map[string]bool{"logged_out": true})
}
func (s *Server) user(r *http.Request) (map[string]any, bool) {
	raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if raw == "" {
		return nil, false
	}
	payload, err := auth.DecodeToken(s.cfg.TokenSecret, raw)
	return payload, err == nil
}
func (s *Server) require(first string, args ...any) http.HandlerFunc {
	allowed := []string{first}
	var handler func(http.ResponseWriter, *http.Request, map[string]any)
	for _, arg := range args {
		switch value := arg.(type) {
		case string:
			allowed = append(allowed, value)
		case func(http.ResponseWriter, *http.Request, map[string]any):
			handler = value
		}
	}
	return func(w http.ResponseWriter, r *http.Request) {
		payload, valid := s.user(r)
		if !valid {
			fail(w, 401, "invalid_token", "登录状态无效或已过期")
			return
		}
		if handler == nil {
			fail(w, 500, "handler_missing", "服务端路由配置错误")
			return
		}
		if !auth.Role(payload, allowed...) {
			fail(w, 403, "forbidden", "没有权限执行此操作")
			return
		}
		if !s.activeAccount(r, payload) {
			fail(w, 403, "account_disabled", "学生账号已停用或不存在，请联系教师")
			return
		}
		handler(w, r, payload)
	}
}

func (s *Server) activeAccount(r *http.Request, payload map[string]any) bool {
	if !auth.Role(payload, "student") {
		return true
	}
	var status string
	err := s.store.DB.QueryRow(r.Context(), "SELECT status FROM students WHERE id=$1", auth.StudentID(payload)).Scan(&status)
	return err == nil && status == "active"
}

func page(r *http.Request) (int, int) {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	l, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if p < 1 {
		p = 1
	}
	if l < 1 || l > 100 {
		l = 20
	}
	return p, l
}
func meta(page, limit, total int) map[string]any {
	return map[string]any{"page": page, "limit": limit, "total": total}
}
func now() string                         { return time.Now().UTC().Format(time.RFC3339) }
func id(r *http.Request) string           { return r.PathValue("id") }
func ctx(r *http.Request) context.Context { return r.Context() }
func _fmt(v any) string                   { return fmt.Sprint(v) }
func newID(prefix string) string {
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	return prefix + "_" + fmt.Sprintf("%x", raw)
}
