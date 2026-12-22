package httpapi

import (
	"math"
	"strings"
)

func validGeneratedCases(cases []any, expected int) bool {
	if expected < 1 || expected > 10 || len(cases) != expected {
		return false
	}
	for _, raw := range cases {
		item, ok := raw.(map[string]any)
		if !ok {
			return false
		}
		title, _ := item["title"].(string)
		if strings.TrimSpace(title) == "" {
			return false
		}
		patient, ok := item["patient"].(map[string]any)
		if !ok {
			return false
		}
		name, _ := patient["name"].(string)
		sex, _ := patient["sex"].(string)
		age, ok := patient["age"].(float64)
		if strings.TrimSpace(name) == "" || (sex != "男" && sex != "女") || !ok || age < 0 || age > 120 || math.Trunc(age) != age {
			return false
		}
		content, ok := item["content"].(map[string]any)
		if !ok {
			return false
		}
		for _, key := range []string{"chief", "present", "past", "exam", "diagnosis", "assessment", "goalShort", "goalLong", "education", "inquiryPoints", "referenceAnswer", "scoringPoints", "educationQuestions"} {
			value, _ := content[key].(string)
			if strings.TrimSpace(value) == "" {
				return false
			}
		}
	}
	return true
}
