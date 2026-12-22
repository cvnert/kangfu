package httpapi

import (
	"encoding/json"
	"net/http"

	"rehab-platform/server/internal/store"
)

func (s *Server) dimensions(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	query := "SELECT id,module,name,max_score,sort_order FROM dimensions WHERE enabled=1"
	args := []any{}
	if module := r.URL.Query().Get("module"); module != "" {
		query += " AND module=$1"
		args = append(args, module)
	}
	query += " ORDER BY module,sort_order"
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, module, name string
		var max float64
		var order int
		_ = rows.Scan(&id, &module, &name, &max, &order)
		result = append(result, map[string]any{"id": id, "module": module, "name": name, "max_score": max, "sort_order": order})
	}
	ok(w, result)
}
func (s *Server) createDimension(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input struct {
		Module    string  `json:"module"`
		Name      string  `json:"name"`
		MaxScore  float64 `json:"max_score"`
		SortOrder int     `json:"sort_order"`
	}
	if body(r, &input) != nil || input.Module == "" || input.Name == "" || input.MaxScore <= 0 {
		fail(w, 422, "validation_error", "评分维度参数不完整")
		return
	}
	did := newID("dim")
	if _, err := s.store.DB.Exec(ctx(r), "INSERT INTO dimensions VALUES($1,$2,$3,$4,$5,1)", did, input.Module, input.Name, input.MaxScore, input.SortOrder); err != nil {
		fail(w, 409, "duplicate", err.Error())
		return
	}
	ok(w, map[string]any{"id": did, "module": input.Module, "name": input.Name, "max_score": input.MaxScore, "sort_order": input.SortOrder})
}
func (s *Server) gradingRules(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var rules string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT rules_json FROM grading_rules WHERE id=1").Scan(&rules); err != nil {
		fail(w, 404, "not_found", "评分规则不存在")
		return
	}
	var result any
	_ = json.Unmarshal([]byte(rules), &result)
	ok(w, result)
}
func (s *Server) updateGradingRules(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input map[string]any
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "请求体格式错误")
		return
	}
	raw := store.JSON(input)
	if _, err := s.store.DB.Exec(ctx(r), "UPDATE grading_rules SET rules_json=$1,updated_at=$2 WHERE id=1", raw, now()); err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	ok(w, input)
}
func (s *Server) analysis(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), "SELECT module,AVG(COALESCE(teacher_score,ai_score)) FROM submissions GROUP BY module")
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	scores := map[string]float64{}
	for rows.Next() {
		var module string
		var score float64
		_ = rows.Scan(&module, &score)
		scores[module] = score
	}
	ok(w, map[string]any{"moduleScores": scores, "recommendation": "优先补强得分率最低的环节。"})
}
func (s *Server) growth(w http.ResponseWriter, r *http.Request, _ map[string]any) { ok(w, []any{}) }
