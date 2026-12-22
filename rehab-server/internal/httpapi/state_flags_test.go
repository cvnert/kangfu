package httpapi

import "testing"

func TestStateFlagsAcceptJSONBooleanAndLegacyInteger(t *testing.T) {
	for _, value := range []any{true, float64(1), 1} {
		if boolInt(map[string]any{"flag": value}, "flag") != 1 {
			t.Errorf("enabled/archive flag lost for %T", value)
		}
	}
	for _, value := range []any{false, float64(0), 0, nil, "false"} {
		if boolInt(map[string]any{"flag": value}, "flag") != 0 {
			t.Errorf("unexpected true: %v", value)
		}
	}
}
