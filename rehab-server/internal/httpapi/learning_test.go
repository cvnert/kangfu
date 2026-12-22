package httpapi

import "testing"

func TestSimulationUsesOnlyTeacherValues(t *testing.T) {
	fields := map[string]any{"exercises": `[{"name":"活动观察","reference":2}]`}
	payload := map[string]any{"simulation": []any{map[string]any{"name": "其他", "reference": 4, "analysis": "观察理由", "value": float64(3)}}}
	if !evaluateExercise(fields, payload) {
		t.Fatal("valid student answer rejected")
	}
	saved := payload["simulation"].([]map[string]any)[0]
	if saved["reference"] != float64(2) || saved["value"] != float64(3) || saved["name"] != "活动观察" {
		t.Fatalf("incorrect saved simulation: %v", saved)
	}
	if evaluateExercise(fields, map[string]any{}) {
		t.Fatal("missing observation accepted")
	}
	publicExercises(fields)
	if _, ok := exercises(fields)[0]["reference"]; ok {
		t.Fatal("reference score present in student case")
	}
}
