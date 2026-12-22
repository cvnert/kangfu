package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"rehab-platform/server/internal/store"
)

func (s *Server) cases(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	pageNo, limit := page(r)
	clauses := []string{"1=1"}
	args := []any{}
	for _, item := range []struct{ key, column string }{{"status", "status"}, {"rehab_type_id", "rehab_type_id"}, {"disease_id", "disease_id"}} {
		if value := r.URL.Query().Get(item.key); value != "" {
			args = append(args, value)
			clauses = append(clauses, item.column+"=$"+strconv.Itoa(len(args)))
		}
	}
	totalQuery := "SELECT COUNT(*) FROM cases WHERE " + strings.Join(clauses, " AND ")
	var total int
	if err := s.store.DB.QueryRow(ctx(r), totalQuery, args...).Scan(&total); err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	query := "SELECT id,title,rehab_type_id,disease_id,difficulty,source,status,patient_json,content_json,tags_json,created_at,updated_at FROM cases WHERE " + strings.Join(clauses, " AND ") + " ORDER BY updated_at DESC LIMIT $" + strconv.Itoa(len(args)+1) + " OFFSET $" + strconv.Itoa(len(args)+2)
	args = append(args, limit, (pageNo-1)*limit)
	rows, err := s.store.DB.Query(ctx(r), query, args...)
	if err != nil {
		fail(w, 500, "database_error", err.Error())
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var id, title, typeID, diseaseID, difficulty, source, status, patient, content, tags, created, updated string
		if err = rows.Scan(&id, &title, &typeID, &diseaseID, &difficulty, &source, &status, &patient, &content, &tags, &created, &updated); err != nil {
			fail(w, 500, "database_error", err.Error())
			return
		}
		result = append(result, caseMap(id, title, typeID, diseaseID, difficulty, source, status, patient, content, tags, created, updated))
	}
	ok(w, map[string]any{"items": result, "meta": meta(pageNo, limit, total)})
}

func caseMap(id, title, typeID, diseaseID, difficulty, source, status, patient, content, tags, created, updated string) map[string]any {
	var p, c, t any
	_ = json.Unmarshal([]byte(patient), &p)
	_ = json.Unmarshal([]byte(content), &c)
	_ = json.Unmarshal([]byte(tags), &t)
	return map[string]any{"id": id, "title": title, "rehab_type_id": typeID, "disease_id": diseaseID, "difficulty": difficulty, "source": source, "status": status, "patient": normalizePatient(p), "content": c, "tags": t, "created_at": created, "updated_at": updated}
}

func (s *Server) createCase(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		Title       string         `json:"title"`
		RehabTypeID string         `json:"rehab_type_id"`
		DiseaseID   string         `json:"disease_id"`
		Difficulty  string         `json:"difficulty"`
		Source      string         `json:"source"`
		Patient     map[string]any `json:"patient"`
		Content     map[string]any `json:"content"`
		Tags        []string       `json:"tags"`
	}
	if body(r, &input) != nil || input.Title == "" || input.RehabTypeID == "" || input.DiseaseID == "" {
		fail(w, 422, "validation_error", "病例标题、康复类型和病种不能为空")
		return
	}
	if len(educationGoals(input.Content["educationGoals"])) > 12 {
		fail(w, 422, "validation_error", "宣教目标最多 12 项")
		return
	}
	if input.Difficulty == "" {
		input.Difficulty = "基础"
	}
	if input.Source == "" {
		input.Source = "manual"
	}
	nowText := now()
	cid := newID("case")
	_, err := s.store.DB.Exec(ctx(r), "INSERT INTO cases VALUES($1,$2,$3,$4,$5,$6,'draft',$7,$8,$9,$10,$11,$11)", cid, input.Title, input.RehabTypeID, input.DiseaseID, input.Difficulty, input.Source, store.JSON(input.Patient), store.JSON(input.Content), store.JSON(input.Tags), fmt.Sprint(user["sub"]), nowText)
	if err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	ok(w, map[string]any{"id": cid, "status": "draft"})
}

func (s *Server) updateCase(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input map[string]any
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "请求体格式错误")
		return
	}
	cid := id(r)
	sets := []string{}
	args := []any{}
	if value, exists := input["title"]; exists {
		args = append(args, value)
		sets = append(sets, "title=$"+strconv.Itoa(len(args)))
	}
	if value, exists := input["status"]; exists {
		args = append(args, value)
		sets = append(sets, "status=$"+strconv.Itoa(len(args)))
	}
	if value, exists := input["patient"]; exists {
		args = append(args, store.JSON(value))
		sets = append(sets, "patient_json=$"+strconv.Itoa(len(args)))
	}
	if value, exists := input["content"]; exists {
		if content, valid := value.(map[string]any); valid && len(educationGoals(content["educationGoals"])) > 12 {
			fail(w, 422, "validation_error", "宣教目标最多 12 项")
			return
		}
		args = append(args, store.JSON(value))
		sets = append(sets, "content_json=$"+strconv.Itoa(len(args)))
	}
	if value, exists := input["tags"]; exists {
		args = append(args, store.JSON(value))
		sets = append(sets, "tags_json=$"+strconv.Itoa(len(args)))
	}
	if len(sets) == 0 {
		fail(w, 422, "empty_update", "没有可更新字段")
		return
	}
	args = append(args, now(), cid)
	command := "UPDATE cases SET " + strings.Join(sets, ",") + " ,updated_at=$" + strconv.Itoa(len(args)-1) + " WHERE id=$" + strconv.Itoa(len(args))
	if _, err := s.store.DB.Exec(ctx(r), command, args...); err != nil {
		fail(w, 422, "database_error", err.Error())
		return
	}
	ok(w, map[string]any{"id": cid, "updated": true})
}

func (s *Server) publishCases(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	var input struct {
		CaseIDs     []string `json:"case_ids"`
		RehabTypeID string   `json:"rehab_type_id"`
		DiseaseID   string   `json:"disease_id"`
	}
	if body(r, &input) != nil || len(input.CaseIDs) == 0 {
		fail(w, 422, "validation_error", "case_ids 不能为空")
		return
	}
	changed := 0
	for _, cid := range input.CaseIDs {
		result, err := s.store.DB.Exec(ctx(r), "UPDATE cases SET status='published',rehab_type_id=$1,disease_id=$2,updated_at=$3 WHERE id=$4", input.RehabTypeID, input.DiseaseID, now(), cid)
		if err == nil {
			changed += int(result.RowsAffected())
		}
	}
	ok(w, map[string]any{"published": changed})
}

func (s *Server) generateCases(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input map[string]any
	if body(r, &input) != nil {
		fail(w, 422, "validation_error", "请求体格式错误")
		return
	}
	result, err := agentRequest(s.cfg.AgentURL+"/v1/agent/cases/generate", input)
	if err != nil {
		fail(w, 503, "agent_unavailable", "病例生成失败，请稍后重试；当前病例不会丢失")
		return
	}
	data, _ := result["data"].(map[string]any)
	generated, _ := data["cases"].([]any)
	expected := 1
	if count, ok := input["count"].(float64); ok {
		expected = int(count)
	}
	if !validGeneratedCases(generated, expected) {
		fail(w, 503, "invalid_generated_case", "生成病例资料不完整，本批未保存，请重试")
		return
	}
	rehabTypeName, _ := input["rehab_type"].(string)
	diseaseName, _ := input["disease"].(string)
	difficulty, _ := input["difficulty"].(string)
	var typeID, diseaseID string
	if err := s.store.DB.QueryRow(ctx(r), "SELECT id FROM rehab_types WHERE name=$1 AND enabled=1", rehabTypeName).Scan(&typeID); err != nil {
		fail(w, 422, "taxonomy_not_found", "康复类型不存在")
		return
	}
	if err := s.store.DB.QueryRow(ctx(r), "SELECT id FROM diseases WHERE rehab_type_id=$1 AND name=$2", typeID, diseaseName).Scan(&diseaseID); err != nil {
		fail(w, 422, "taxonomy_not_found", "病种不存在")
		return
	}
	created := []any{}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "暂时无法保存病例，请稍后重试")
		return
	}
	defer tx.Rollback(ctx(r))
	for _, raw := range generated {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		title, _ := item["title"].(string)
		if title == "" {
			continue
		}
		cid := newID("case")
		patient := item["patient"]
		content := item["content"]
		tags := item["tags"]
		if _, err := tx.Exec(ctx(r), "INSERT INTO cases VALUES($1,$2,$3,$4,$5,'ai','draft',$6,$7,$8,$9,$10,$10)", cid, title, typeID, diseaseID, difficulty, store.JSON(patient), store.JSON(content), store.JSON(tags), fmt.Sprint(user["sub"]), now()); err != nil {
			fail(w, 422, "database_error", "保存 AI 病例草稿失败")
			return
		}
		created = append(created, map[string]any{"id": cid, "title": title, "rehab_type_id": typeID, "disease_id": diseaseID, "difficulty": difficulty, "source": "ai", "status": "draft", "patient": patient, "content": content, "tags": tags})
	}
	if err := tx.Commit(ctx(r)); err != nil {
		fail(w, 500, "database_error", "保存病例失败，请稍后重试")
		return
	}
	ok(w, map[string]any{"cases": created, "provider": data["provider"]})
}
