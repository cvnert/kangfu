package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Model generation can exceed the old twelve-second proxy timeout.
func TestAgentRequestAllowsModelLatency(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(13 * time.Second)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"score":0,"provider":"model"}}`)
	}))
	defer upstream.Close()
	result, err := agentRequest(upstream.URL, map[string]any{"module": "inquiry"})
	if err != nil {
		t.Fatalf("a valid slow model response must succeed: %v", err)
	}
	if result["data"].(map[string]any)["score"] != float64(0) {
		t.Fatal("zero is a valid score")
	}
}
