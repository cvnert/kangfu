package httpapi

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"regexp"
	"rehab-platform/server/internal/auth"
	"strings"
)

var inquiryRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

func (s *Server) startInquiry(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		CaseID string `json:"case_id"`
	}
	if body(r, &input) != nil || strings.TrimSpace(input.CaseID) == "" {
		fail(w, 422, "validation_error", "请选择病例")
		return
	}
	var exists bool
	if err := s.store.DB.QueryRow(ctx(r), "SELECT EXISTS(SELECT 1 FROM cases WHERE id=$1 AND status='published')", input.CaseID).Scan(&exists); err != nil {
		fail(w, 500, "database_error", "读取病例失败")
		return
	}
	if !exists {
		fail(w, 404, "not_found", "病例不存在或尚未发布")
		return
	}
	sessionID, started := newID("inquiry"), now()
	if _, err := s.store.DB.Exec(ctx(r), "INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at) VALUES($1,$2,$3,'active',$4)", sessionID, input.CaseID, auth.StudentID(user), started); err != nil {
		fail(w, 500, "database_error", "创建问诊会话失败")
		return
	}
	ok(w, map[string]any{"id": sessionID, "case_id": input.CaseID, "status": "active", "started_at": started, "messages": []any{}})
}

func inquiryMessageIDs(sessionID, requestID string) (string, string) {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(sessionID+":"+requestID)))
	return "msg_device_u_" + hash, "msg_device_p_" + hash
}

// Existing student text and generated replies are retained across network retries.
func (s *Server) replayInquiry(w http.ResponseWriter, r *http.Request, sessionID, userID, replyID, text string, exam bool) bool {
	var original string
	err := s.store.DB.QueryRow(ctx(r), "SELECT content FROM inquiry_messages WHERE id=$1 AND session_id=$2", userID, sessionID).Scan(&original)
	if errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	if err != nil {
		fail(w, 500, "database_error", "读取问诊重试记录失败")
		return true
	}
	if original != text {
		fail(w, 409, "request_conflict", "该请求已用于其他问题，请恢复原问题后重试")
		return true
	}
	var reply, created, guidanceRaw, speaker string
	err = s.store.DB.QueryRow(ctx(r), "SELECT m.content,m.created_at,s.guidance_json,m.role FROM inquiry_messages m JOIN inquiry_sessions s ON s.id=m.session_id WHERE m.id=$1 AND m.session_id=$2", replyID, sessionID).Scan(&reply, &created, &guidanceRaw, &speaker)
	if errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	if err != nil {
		fail(w, 500, "database_error", "读取患者回复失败")
		return true
	}
	var guidance any
	if !exam {
		_ = json.Unmarshal([]byte(guidanceRaw), &guidance)
	}
	response := map[string]any{"session_id": sessionID, "message": map[string]any{"id": replyID, "role": speaker, "text": reply, "created_at": created}, "guidance": guidance, "provider": "saved"}
	if exam {
		response["question_id"] = userID
	}
	ok(w, response)
	return true
}
