package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"rehab-platform/server/internal/store"
)

// Coverage is additive metadata in payload_json. Original answers and grades are immutable here.
func coveragePatch(data map[string]any) (map[string]any, bool) {
	points, ok := data["infoPoints"].([]any)
	if !ok || len(points) == 0 || len(points) > 30 || data["coverage_version"] != float64(1) {
		return nil, false
	}
	for _, item := range points {
		point, ok := item.(map[string]any)
		if !ok {
			return nil, false
		}
		name, ok := point["name"].(string)
		if !ok || strings.TrimSpace(name) == "" {
			return nil, false
		}
		if hit, exists := point["hit"]; exists && hit != nil {
			if _, ok := hit.(bool); !ok {
				return nil, false
			}
		}
	}
	return map[string]any{"infoPoints": points, "infoPointAnalysis": map[string]any{
		"version": 1, "provider": "model", "analyzedAt": now(),
	}}, true
}

func hasInquiryMessages(payload map[string]any) bool {
	for _, key := range []string{"messages", "transcript"} {
		if list, ok := payload[key].([]any); ok && len(list) > 0 {
			return true
		}
	}
	return false
}

func (s *Server) analyzeSubmissionCoverage(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	sid := id(r)
	if _, busy := s.coverageLocks.LoadOrStore(sid, true); busy {
		w.Header().Set("Retry-After", "3")
		fail(w, 429, "coverage_in_progress", "该提交正在分析中，请稍后查看")
		return
	}
	defer s.coverageLocks.Delete(sid)
	var module, payloadJSON, title, contentJSON, patientJSON string
	err := s.store.DB.QueryRow(ctx(r), `SELECT sub.module,sub.payload_json,c.title,c.content_json,c.patient_json FROM submissions sub JOIN cases c ON c.id=sub.case_id WHERE sub.id=$1`, sid).Scan(&module, &payloadJSON, &title, &contentJSON, &patientJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not_found", "提交记录不存在")
		return
	}
	if err != nil {
		fail(w, 500, "database_error", "读取问诊记录失败")
		return
	}
	if module != "inquiry" {
		fail(w, 422, "invalid_module", "仅问诊支持信息点覆盖分析")
		return
	}
	var payload map[string]any
	if json.Unmarshal([]byte(payloadJSON), &payload) != nil || !hasInquiryMessages(payload) {
		fail(w, 422, "missing_transcript", "该提交没有可分析的对话原文")
		return
	}
	if metadata, hasMetadata := payload["infoPointAnalysis"].(map[string]any); hasMetadata && metadata["version"] == float64(1) {
		if points, hasPoints := payload["infoPoints"].([]any); hasPoints && len(points) > 0 {
			okResponse := map[string]any{"infoPoints": points, "infoPointAnalysis": metadata, "cached": true}
			ok(w, okResponse)
			return
		}
	}
	var content, patient any
	_ = json.Unmarshal([]byte(contentJSON), &content)
	if fields, ok := content.(map[string]any); ok {
		delete(fields, "disclosures")
		delete(fields, "familyFacts")
		delete(fields, "exercises")
	}
	_ = json.Unmarshal([]byte(patientJSON), &patient)
	// Do not send previous model judgments as evidence for re-analysis.
	delete(payload, "infoPoints")
	delete(payload, "infoPointAnalysis")
	delete(payload, "timeline")
	delete(payload, "comments")
	delete(payload, "coachUses")
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/inquiry/coverage", map[string]any{
		"module": module, "case": map[string]any{"title": title, "content": content, "patient": patient}, "payload": payload,
	})
	if err != nil {
		fail(w, 503, "agent_unavailable", agentUserMessage(err))
		return
	}
	data, _ := result["data"].(map[string]any)
	if data == nil {
		data = result
	}
	patch, valid := coveragePatch(data)
	if !valid {
		fail(w, 503, "agent_invalid_response", "信息点覆盖分析结果不完整，请重试")
		return
	}
	// Patch just these keys, retaining concurrent score adjustments and raw dialogue.
	_, err = s.store.DB.Exec(ctx(r), "UPDATE submissions SET payload_json=(payload_json::jsonb || $2::jsonb)::text WHERE id=$1", sid, store.JSON(patch))
	if err != nil {
		fail(w, 500, "database_error", "保存信息点覆盖分析失败")
		return
	}
	ok(w, patch)
}
