package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rehab-platform/server/internal/config"
)

func TestTrainingQuestionRejectsUnauthenticatedRequests(t *testing.T) {
	server := New(config.Config{}, nil)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/student/training/questions", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
}

func TestTrainingQuestionValidatesAgentResponse(t *testing.T) {
	for _, test := range []struct {
		name   string
		answer string
		status int
	}{
		{"valid zero-based answer", "0", http.StatusOK},
		{"invalid answer", "4", http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request trainingQuestionRequest
				err := json.NewDecoder(r.Body).Decode(&request)
				if err != nil || r.URL.Path != "/v1/agent/training/questions" || request.Topic != "评定工具选择" {
					t.Errorf("unexpected training request: %v, %s, %+v", err, r.URL.Path, request)
				}
				fmt.Fprintf(w, `{"data":{"stem":"如何选择评定工具？","options":["选项一","选项二","选项三","选项四"],"answer_index":%s,"explanation":"根据功能问题选择。"}}`, test.answer)
			}))
			defer upstream.Close()
			server := New(config.Config{AgentURL: upstream.URL}, nil)
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"module":"assessment","topic":"评定工具选择"}`))
			server.generateTrainingQuestion(response, request, map[string]any{"student_id": "student-a"})
			if response.Code != test.status {
				t.Fatalf("expected %d, got %d: %s", test.status, response.Code, response.Body)
			}
		})
	}
}
