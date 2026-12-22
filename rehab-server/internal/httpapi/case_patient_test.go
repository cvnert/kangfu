package httpapi

import (
	"net/http"
	"net/http/httptest"
	"rehab-platform/server/internal/config"
	"strings"
	"testing"
)

func TestGenerateCasesRejectsMalformedBatchBeforeDatabaseWrites(t *testing.T) {
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"cases":[{"title":"骨折病例","patient":"女，78岁，退休","content":{},"tags":[]}]}}`))
	}))
	defer agent.Close()
	s := New(config.Config{AgentURL: agent.URL}, nil)
	w := httptest.NewRecorder()
	s.generateCases(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"rehab_type":"骨科","disease":"骨折","difficulty":"基础","count":1}`)), nil)
	if w.Code != 503 {
		t.Fatalf("malformed batch must be rejected before writes: %d", w.Code)
	}
}

func TestCaseResponsesExposeLegacyPatientAsFieldsWithoutInventingName(t *testing.T) {
	for _, sample := range []struct{ raw, name, sex, age, occupation string }{
		{`"女，78岁，退休"`, "", "女", "78", "退休"},
		{`"男性，65岁，退休工人"`, "", "男", "65", "退休工人"},
		{`{"name":"张建国","sex":"男","age":"62","occupation":"工人"}`, "张建国", "男", "62", "工人"},
		{`null`, "", "", "", ""},
	} {
		t.Run(sample.raw, func(t *testing.T) {
			c := caseMap("id", "title", "r", "d", "基础", "ai", "draft", sample.raw, `{}`, `[]`, "", "")
			p, ok := c["patient"].(map[string]any)
			if !ok {
				t.Fatalf("patient must always be an object, got %T", c["patient"])
			}
			for key, want := range map[string]string{"name": sample.name, "sex": sample.sex, "age": sample.age, "occupation": sample.occupation} {
				if p[key] != want {
					t.Errorf("%s: got %v, want %q", key, p[key], want)
				}
			}
		})
	}
}
