package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"rehab-platform/server/internal/auth"
)

type trainingQuestionRequest struct {
	Module       string `json:"module"`
	Topic        string `json:"topic"`
	PreviousStem string `json:"previous_stem"`
}

type trainingQuestion struct {
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	AnswerIndex *int     `json:"answer_index"`
	Explanation string   `json:"explanation"`
}

func (question trainingQuestion) valid() bool {
	if strings.TrimSpace(question.Stem) == "" || strings.TrimSpace(question.Explanation) == "" ||
		len(question.Options) != 4 || question.AnswerIndex == nil ||
		*question.AnswerIndex < 0 || *question.AnswerIndex >= len(question.Options) {
		return false
	}
	options := make(map[string]bool, 4)
	for _, option := range question.Options {
		option = strings.TrimSpace(option)
		if option == "" || options[option] {
			return false
		}
		options[option] = true
	}
	return true
}

func (s *Server) generateTrainingQuestion(w http.ResponseWriter, r *http.Request, user map[string]any) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input trainingQuestionRequest
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
		utf8.RuneCountInString(input.Topic) > 80 || utf8.RuneCountInString(input.PreviousStem) > 450 {
		fail(w, 422, "validation_error", "出题参数无效")
		return
	}
	switch input.Module {
	case "inquiry", "assessment", "treatment", "education":
	default:
		fail(w, 422, "validation_error", "请选择有效的实训环节")
		return
	}
	studentID := auth.StudentID(user)
	if _, busy := s.trainingBusy.LoadOrStore(studentID, true); busy {
		fail(w, http.StatusTooManyRequests, "training_busy", "出题请求过于频繁，请稍后再试")
		return
	}
	select {
	case s.trainingSlots <- struct{}{}:
		defer func() {
			<-s.trainingSlots
			time.AfterFunc(2*time.Second, func() { s.trainingBusy.Delete(studentID) })
		}()
	default:
		s.trainingBusy.Delete(studentID)
		fail(w, http.StatusTooManyRequests, "training_busy", "AI 出题服务繁忙，请稍后再试")
		return
	}

	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/training/questions", input)
	if err != nil {
		message := "AI 出题暂时不可用，请稍后重试"
		if serviceErr, ok := err.(*agentServiceError); ok {
			message = serviceErr.message
		}
		fail(w, http.StatusServiceUnavailable, "agent_unavailable", message)
		return
	}
	raw, err := json.Marshal(result["data"])
	var question trainingQuestion
	if err != nil || json.Unmarshal(raw, &question) != nil || !question.valid() {
		fail(w, http.StatusServiceUnavailable, "agent_invalid_response", "AI 未生成完整的专项题目，请重试")
		return
	}
	if r.URL.Path == "/v1/student/training/records" {
		s.saveTrainingQuestion(w, r, user, input, question)
		return
	}
	ok(w, question)
}
