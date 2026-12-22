package httpapi

import (
	"regexp"
	"strconv"
	"strings"
)

var patientAge = regexp.MustCompile(`^(\d{1,3})\s*岁$`)

// Older generated cases stored a short description instead of a JSON object.
// Preserve it and expose only facts actually present; never invent a name.
func normalizePatient(raw any) map[string]any {
	p := map[string]any{"name": "", "sex": "", "age": "", "occupation": ""}
	if fields, ok := raw.(map[string]any); ok {
		for key, value := range fields {
			if value != nil {
				p[key] = value
			}
		}
		return p
	}
	description, ok := raw.(string)
	if !ok || strings.TrimSpace(description) == "" {
		return p
	}
	p["description"] = description
	parts := strings.FieldsFunc(description, func(r rune) bool { return r == '，' || r == ',' || r == '、' || r == '；' || r == ';' })
	for _, part := range parts {
		part = strings.TrimSpace(part)
		switch part {
		case "男", "男性":
			p["sex"] = "男"
		case "女", "女性":
			p["sex"] = "女"
		default:
			if age := patientAge.FindStringSubmatch(part); len(age) == 2 {
				value, _ := strconv.Atoi(age[1])
				if value <= 120 {
					p["age"] = age[1]
				}
			}
		}
	}
	// Only the known historical three-part format has an occupation field.
	if len(parts) == 3 && p["sex"] != "" && p["age"] != "" {
		p["occupation"] = strings.TrimSpace(parts[2])
	}
	return p
}
