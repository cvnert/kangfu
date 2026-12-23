package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
)

// Reuse the connection holding the advisory lock for all reads in that request.
// Otherwise concurrent instances can consume every pooled connection while each
// request waits for a second connection to read its view or permissions.
type journeyConnectionKey struct{}
type journeyReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (s *Server) journeyDB(r *http.Request) journeyReader {
	if conn, ok := r.Context().Value(journeyConnectionKey{}).(*pgxpool.Conn); ok {
		return conn
	}
	return s.store.DB
}

type journeyError struct {
	status  int
	message string
}

func (e journeyError) Error() string { return e.message }
func journeyFail(w http.ResponseWriter, err error) {
	var failure journeyError
	if errors.As(err, &failure) {
		fail(w, failure.status, "journey_error", failure.message)
		return
	}
	fail(w, 500, "journey_error", "连续实训操作未完成，已保存记录不会丢失")
}
func (s *Server) journeyAgent(r *http.Request, path string, input any) (map[string]any, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(r.Context(), "POST", s.cfg.AgentURL+"/v1/agent/journey/"+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 90 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		return nil, journeyError{503, "连续实训服务暂不可用，原记录和输入已保留，请重试"}
	}
	defer response.Body.Close()
	var result struct {
		Data   map[string]any `json:"data"`
		Detail any            `json:"detail"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&result) != nil {
		return nil, journeyError{503, "实训服务返回异常，请重试"}
	}
	if response.StatusCode >= 300 {
		message := "实训资料或请求格式不完整，请核对填写内容"
		if detail, ok := result.Detail.(string); ok && len([]rune(detail)) < 300 {
			message = detail
		}
		status := 503
		if response.StatusCode == 422 {
			status = 422
		}
		return nil, journeyError{status, message}
	}
	if result.Data == nil {
		return nil, journeyError{503, "实训服务返回异常，请重试"}
	}
	return result.Data, nil
}

func (s *Server) ownsJourneyCase(r *http.Request, user map[string]any) bool {
	var owner string
	return s.journeyDB(r).QueryRow(ctx(r), "SELECT created_by FROM cases WHERE id=$1", id(r)).Scan(&owner) == nil && (owner == fmt.Sprint(user["sub"]) || auth.Role(user, "admin"))
}
func (s *Server) journeyTemplate(w http.ResponseWriter, r *http.Request, user map[string]any) {
	if !s.ownsJourneyCase(r, user) {
		fail(w, 403, "forbidden", "只能配置自己的病例，管理员可管理全部病例")
		return
	}
	if r.Method == "PUT" {
		var input struct {
			Revision int            `json:"revision"`
			Template map[string]any `json:"template"`
		}
		if body(r, &input) != nil || input.Revision < 0 {
			fail(w, 422, "validation_error", "模板版本或内容无效")
			return
		}
		normalized, err := s.journeyAgent(r, "validate", input.Template)
		if err != nil {
			journeyFail(w, err)
			return
		}
		result, err := s.store.DB.Exec(ctx(r), `INSERT INTO journey_drafts(case_id,revision,template_json,updated_by,updated_at)
   SELECT $1,1,$2,$3,$4 WHERE $5=0 ON CONFLICT(case_id) DO NOTHING`, id(r), store.JSON(normalized), fmt.Sprint(user["sub"]), now(), input.Revision)
		if err != nil {
			journeyFail(w, err)
			return
		}
		if result.RowsAffected() == 0 {
			result, err = s.store.DB.Exec(ctx(r), `UPDATE journey_drafts SET revision=revision+1,template_json=$2,updated_by=$3,updated_at=$4 WHERE case_id=$1 AND revision=$5`, id(r), store.JSON(normalized), fmt.Sprint(user["sub"]), now(), input.Revision)
			if err != nil {
				journeyFail(w, err)
				return
			}
			if result.RowsAffected() == 0 {
				fail(w, 409, "conflict", "草稿已被修改，请刷新后重试")
				return
			}
		}
	}
	var raw []byte
	var revision int
	err := s.journeyDB(r).QueryRow(ctx(r), "SELECT revision,template_json FROM journey_drafts WHERE case_id=$1", id(r)).Scan(&revision, &raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		journeyFail(w, err)
		return
	}
	var draft any
	if len(raw) > 0 {
		if json.Unmarshal(raw, &draft) != nil {
			journeyFail(w, errors.New("invalid draft"))
			return
		}
	}
	rows, err := s.journeyDB(r).Query(ctx(r), "SELECT id,revision,published_at FROM journey_versions WHERE case_id=$1 ORDER BY revision DESC", id(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer rows.Close()
	versions := []any{}
	for rows.Next() {
		var key, at string
		var v int
		if rows.Scan(&key, &v, &at) != nil {
			journeyFail(w, errors.New("version read"))
			return
		}
		versions = append(versions, map[string]any{"id": key, "revision": v, "published_at": at})
	}
	ok(w, map[string]any{"revision": revision, "template": draft, "versions": versions})
}
func (s *Server) publishJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	if !s.ownsJourneyCase(r, user) {
		fail(w, 403, "forbidden", "无权发布此病例")
		return
	}
	var input struct {
		Revision int  `json:"revision"`
		Reviewed bool `json:"reviewed"`
	}
	if body(r, &input) != nil || !input.Reviewed || input.Revision < 1 {
		fail(w, 422, "review_required", "请核对病例和两个阶段的观察资料后确认发布")
		return
	}
	var version string
	err := s.journeyDB(r).QueryRow(ctx(r), `INSERT INTO journey_versions(id,case_id,revision,template_json,published_by,published_at)
 SELECT $1,case_id,revision,template_json,$3,$4 FROM journey_drafts WHERE case_id=$2 AND revision=$5
 ON CONFLICT(case_id,revision) DO UPDATE SET revision=EXCLUDED.revision RETURNING id`, newID("journey_version"), id(r), fmt.Sprint(user["sub"]), now(), input.Revision).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 409, "conflict", "草稿版本已变化，请重新核对")
		return
	}
	if err != nil {
		journeyFail(w, err)
		return
	}
	ok(w, map[string]any{"id": version, "revision": input.Revision})
}
func (s *Server) journeyExample(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	data, err := s.journeyAgent(r, "example", map[string]any{})
	if err != nil {
		journeyFail(w, err)
		return
	}
	ok(w, data)
}
func (s *Server) generateJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	if !s.ownsJourneyCase(r, user) {
		fail(w, 403, "forbidden", "无权配置此病例")
		return
	}
	var input struct {
		SourceText string `json:"source_text"`
	}
	if body(r, &input) != nil || len([]rune(input.SourceText)) > 6000 {
		fail(w, 422, "validation_error", "资料最多6000字")
		return
	}
	var title, p, c string
	if s.journeyDB(r).QueryRow(ctx(r), "SELECT title,patient_json,content_json FROM cases WHERE id=$1", id(r)).Scan(&title, &p, &c) != nil {
		fail(w, 404, "not_found", "病例不存在")
		return
	}
	var patient, content any
	_ = json.Unmarshal([]byte(p), &patient)
	_ = json.Unmarshal([]byte(c), &content)
	data, err := s.journeyAgent(r, "generate", map[string]any{"case": map[string]any{"title": title, "patient": patient, "content": content}, "source_text": input.SourceText})
	if err != nil {
		journeyFail(w, err)
		return
	}
	ok(w, data)
}

func (s *Server) journeyLock(r *http.Request, key string) (*pgxpool.Conn, func(), error) {
	conn, err := s.store.DB.Acquire(ctx(r))
	if err != nil {
		return nil, nil, err
	}
	var locked bool
	err = conn.QueryRow(ctx(r), "SELECT pg_try_advisory_lock(hashtextextended($1,0))", "journey:"+key).Scan(&locked)
	if err != nil || !locked {
		conn.Release()
		if err != nil {
			return nil, nil, err
		}
		return nil, nil, journeyError{409, "这份记录正在处理，请稍后重试同一次操作"}
	}
	release := func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := conn.Exec(c, "SELECT pg_advisory_unlock(hashtextextended($1,0))", "journey:"+key)
		if err != nil {
			_ = conn.Conn().Close(c)
		}
		conn.Release()
	}
	return conn, release, nil
}
func (s *Server) journeyWritable(r *http.Request, assignment, student string) bool {
	var status string
	var deadline *string
	var archived int
	err := s.journeyDB(r).QueryRow(ctx(r), `SELECT a.status,a.deadline,GREATEST(c.is_archived,se.is_archived) FROM assignments a
 JOIN assignment_classes ac ON ac.assignment_id=a.id JOIN students st ON st.class_id=ac.class_id
 JOIN classes c ON c.id=st.class_id JOIN semesters se ON se.id=c.semester_id
 WHERE a.id=$1 AND st.id=$2 AND st.status='active' AND a.journey_version_id IS NOT NULL`, assignment, student).Scan(&status, &deadline, &archived)
	if err != nil || status != "ongoing" || archived != 0 {
		return false
	}
	if deadline != nil {
		end, err := time.Parse(time.RFC3339, *deadline)
		if err != nil || !time.Now().Before(end) {
			return false
		}
	}
	return true
}

func (s *Server) startJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		AssignmentID string `json:"assignment_id"`
	}
	if body(r, &input) != nil || input.AssignmentID == "" {
		fail(w, 422, "validation_error", "请选择连续实训作业")
		return
	}
	student := auth.StudentID(user)
	conn, release, err := s.journeyLock(r, input.AssignmentID+":"+student)
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer release()
	r = r.WithContext(context.WithValue(r.Context(), journeyConnectionKey{}, conn))
	var existing string
	err = conn.QueryRow(ctx(r), "SELECT id FROM journey_instances WHERE assignment_id=$1 AND student_id=$2", input.AssignmentID, student).Scan(&existing)
	if err == nil {
		s.writeJourney(w, r, existing, user)
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		journeyFail(w, err)
		return
	}
	if !s.journeyWritable(r, input.AssignmentID, student) {
		fail(w, 403, "assignment_unavailable", "此作业未分配给你、已截止、已结束或已归档")
		return
	}
	var version string
	var raw []byte
	if conn.QueryRow(ctx(r), "SELECT v.id,v.template_json FROM assignments a JOIN journey_versions v ON v.id=a.journey_version_id WHERE a.id=$1", input.AssignmentID).Scan(&version, &raw) != nil {
		fail(w, 404, "not_found", "连续实训版本不存在")
		return
	}
	var template any
	_ = json.Unmarshal(raw, &template)
	data, err := s.journeyAgent(r, "create", map[string]any{"template": template, "template_version": version})
	if err != nil {
		journeyFail(w, err)
		return
	}
	if data["state"] == nil || data["view"] == nil {
		journeyFail(w, journeyError{503, "创建实训失败，请重试"})
		return
	}
	if !s.journeyWritable(r, input.AssignmentID, student) {
		fail(w, 403, "assignment_unavailable", "作业状态已变化，请返回任务列表")
		return
	}
	iid := newID("journey")
	_, err = conn.Exec(ctx(r), "INSERT INTO journey_instances(id,assignment_id,student_id,state_json,view_json,stage,created_at,updated_at) VALUES($1,$2,$3,$4,$5,'inquiry',$6,$6)", iid, input.AssignmentID, student, store.JSON(data["state"]), store.JSON(data["view"]), now())
	if err != nil {
		journeyFail(w, err)
		return
	}
	s.writeJourney(w, r, iid, user)
}

func (s *Server) journeyOwner(r *http.Request, iid string, user map[string]any) (string, string, bool) {
	var assignment, student, teacher string
	err := s.journeyDB(r).QueryRow(ctx(r), "SELECT i.assignment_id,i.student_id,a.created_by FROM journey_instances i JOIN assignments a ON a.id=i.assignment_id WHERE i.id=$1", iid).Scan(&assignment, &student, &teacher)
	allowed := err == nil && (auth.Role(user, "admin") || auth.Role(user, "teacher") && teacher == fmt.Sprint(user["sub"]) || auth.Role(user, "student") && student == auth.StudentID(user))
	return assignment, student, allowed
}
func (s *Server) writeJourney(w http.ResponseWriter, r *http.Request, iid string, user map[string]any) {
	assignment, student, allowed := s.journeyOwner(r, iid, user)
	if !allowed {
		fail(w, 404, "not_found", "实训记录不存在")
		return
	}
	var raw []byte
	if s.journeyDB(r).QueryRow(ctx(r), "SELECT view_json FROM journey_instances WHERE id=$1", iid).Scan(&raw) != nil {
		journeyFail(w, errors.New("view missing"))
		return
	}
	var view map[string]any
	if json.Unmarshal(raw, &view) != nil {
		journeyFail(w, errors.New("view invalid"))
		return
	}
	view["id"] = iid
	view["assignment_id"] = assignment
	view["student_id"] = student
	view["can_write"] = auth.Role(user, "student") && s.journeyWritable(r, assignment, student) && view["stage"] != "complete"
	rows, err := s.journeyDB(r).Query(ctx(r), "SELECT id,module,teacher_score,adjustment_reason,adjusted_at FROM submissions WHERE journey_instance_id=$1", iid)
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer rows.Close()
	reviews := []any{}
	for rows.Next() {
		var sid, module string
		var score *float64
		var reason, at *string
		if rows.Scan(&sid, &module, &score, &reason, &at) != nil {
			journeyFail(w, errors.New("review read"))
			return
		}
		reviews = append(reviews, map[string]any{"submission_id": sid, "module": module, "score": score, "reason": reason, "at": at})
		if caps, ok := view["capabilities"].([]any); ok {
			for _, raw := range caps {
				if cap, ok := raw.(map[string]any); ok && cap["module"] == module {
					cap["score"] = score
					cap["count_in_formal_results"] = score != nil
					cap["submission_id"] = sid
					if score != nil {
						cap["status"] = "教师已复核"
					}
				}
			}
		}
	}
	view["reviews"] = reviews
	ok(w, view)
}
func (s *Server) getJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	s.writeJourney(w, r, id(r), user)
}

type journeyCommand struct {
	RequestID string         `json:"request_id"`
	Version   int            `json:"version"`
	Command   map[string]any `json:"command"`
}

func journeyReceipt(r *http.Request, conn *pgxpool.Conn, iid, requestID, serialized string) (bool, error) {
	var old string
	err := conn.QueryRow(ctx(r), "SELECT request_json FROM journey_requests WHERE instance_id=$1 AND request_id=$2", iid, requestID).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if old != serialized {
		return false, journeyError{409, "同一次操作的内容不能改变"}
	}
	return true, nil
}
func (s *Server) commandJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input journeyCommand
	if body(r, &input) != nil || len(input.RequestID) < 16 || len(input.RequestID) > 100 || input.Version < 0 || input.Command == nil {
		fail(w, 422, "validation_error", "操作标识、版本或内容无效")
		return
	}
	assignment, student, allowed := s.journeyOwner(r, id(r), user)
	if !allowed {
		fail(w, 404, "not_found", "实训记录不存在")
		return
	}
	conn, release, err := s.journeyLock(r, id(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer release()
	r = r.WithContext(context.WithValue(r.Context(), journeyConnectionKey{}, conn))
	serialized := store.JSON(input)
	done, err := journeyReceipt(r, conn, id(r), input.RequestID, serialized)
	if err != nil {
		journeyFail(w, err)
		return
	}
	if done {
		s.writeJourney(w, r, id(r), user)
		return
	}
	if !s.journeyWritable(r, assignment, student) {
		fail(w, 403, "assignment_unavailable", "作业已截止、结束、归档或不再分配给你，记录可继续查看")
		return
	}
	var raw []byte
	var version int
	if conn.QueryRow(ctx(r), "SELECT state_json,version FROM journey_instances WHERE id=$1", id(r)).Scan(&raw, &version) != nil {
		journeyFail(w, errors.New("state read"))
		return
	}
	if version != input.Version {
		fail(w, 409, "conflict", "记录已在其他窗口更新，请刷新后继续")
		return
	}
	var state any
	_ = json.Unmarshal(raw, &state)
	data, err := s.journeyAgent(r, "transition", map[string]any{"state": state, "command": input.Command})
	if err != nil {
		journeyFail(w, err)
		return
	}
	view, valid := data["view"].(map[string]any)
	if !valid || data["state"] == nil || len(store.JSON(data)) > 6<<20 {
		journeyFail(w, journeyError{503, "实训返回异常或记录过大，原记录已保留"})
		return
	}
	// The deadline and assignment membership may change while the model is responding.
	if !s.journeyWritable(r, assignment, student) {
		fail(w, 403, "assignment_unavailable", "作业状态已变化，本轮未保存，请联系教师")
		return
	}
	tx, err := conn.Begin(ctx(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer tx.Rollback(ctx(r))
	_, err = tx.Exec(ctx(r), "UPDATE journey_instances SET state_json=$2,view_json=$3,version=$4,stage=$5,updated_at=$6 WHERE id=$1", id(r), store.JSON(data["state"]), store.JSON(view), view["version"], view["stage"], now())
	if err == nil {
		_, err = tx.Exec(ctx(r), "INSERT INTO journey_requests VALUES($1,$2,$3)", id(r), input.RequestID, serialized)
	}
	if err == nil {
		err = tx.Commit(ctx(r))
	}
	if err != nil {
		journeyFail(w, err)
		return
	}
	s.writeJourney(w, r, id(r), user)
}

func (s *Server) assignmentJourneys(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var owner string
	if s.journeyDB(r).QueryRow(ctx(r), "SELECT created_by FROM assignments WHERE id=$1 AND journey_version_id IS NOT NULL", id(r)).Scan(&owner) != nil || owner != fmt.Sprint(user["sub"]) && !auth.Role(user, "admin") {
		fail(w, 404, "not_found", "连续实训作业不存在")
		return
	}
	rows, err := s.journeyDB(r).Query(ctx(r), `SELECT st.id,st.sid,st.name,i.id,COALESCE(i.stage,'not_started'),i.updated_at FROM assignment_classes ac JOIN students st ON st.class_id=ac.class_id LEFT JOIN journey_instances i ON i.assignment_id=ac.assignment_id AND i.student_id=st.id WHERE ac.assignment_id=$1 ORDER BY st.sid`, id(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer rows.Close()
	result := []any{}
	for rows.Next() {
		var student, sid, name, stage string
		var iid, at *string
		if rows.Scan(&student, &sid, &name, &iid, &stage, &at) != nil {
			journeyFail(w, errors.New("read progress"))
			return
		}
		result = append(result, map[string]any{"student_id": student, "sid": sid, "name": name, "id": iid, "stage": stage, "updated_at": at})
	}
	ok(w, result)
}

func (s *Server) reviewJourney(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var input struct {
		RequestID string `json:"request_id"`
		Reviews   []struct {
			Module string   `json:"module"`
			Score  *float64 `json:"score"`
			Reason string   `json:"reason"`
		} `json:"reviews"`
	}
	if body(r, &input) != nil || len(input.RequestID) < 16 || len(input.RequestID) > 100 || len(input.Reviews) < 1 || len(input.Reviews) > 3 {
		fail(w, 422, "validation_error", "请填写复核记录")
		return
	}
	assignment, student, allowed := s.journeyOwner(r, id(r), user)
	if !allowed {
		fail(w, 404, "not_found", "实训记录不存在")
		return
	}
	seen := map[string]bool{}
	for _, review := range input.Reviews {
		if (review.Module != "inquiry" && review.Module != "assessment" && review.Module != "treatment") || seen[review.Module] || review.Score == nil || math.IsNaN(*review.Score) || math.IsInf(*review.Score, 0) || *review.Score < 0 || *review.Score > 100 || strings.TrimSpace(review.Reason) == "" || len([]rune(review.Reason)) > 1500 {
			fail(w, 422, "validation_error", "请选择已开展能力，填写0到100分及复核依据")
			return
		}
		seen[review.Module] = true
	}
	conn, release, err := s.journeyLock(r, id(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer release()
	r = r.WithContext(context.WithValue(r.Context(), journeyConnectionKey{}, conn))
	serialized := store.JSON(input)
	done, err := journeyReceipt(r, conn, id(r), input.RequestID, serialized)
	if err != nil {
		journeyFail(w, err)
		return
	}
	if done {
		s.writeJourney(w, r, id(r), user)
		return
	}
	var raw []byte
	var stage, caseID string
	var archived int
	err = conn.QueryRow(ctx(r), `SELECT i.view_json,i.stage,a.case_id,se.is_archived FROM journey_instances i JOIN assignments a ON a.id=i.assignment_id JOIN semesters se ON se.id=a.semester_id WHERE i.id=$1`, id(r)).Scan(&raw, &stage, &caseID, &archived)
	if err != nil {
		journeyFail(w, err)
		return
	}
	if stage != "complete" || archived != 0 {
		fail(w, 409, "review_unavailable", "仅可复核已完成且学期未归档的实训")
		return
	}
	var view map[string]any
	_ = json.Unmarshal(raw, &view)
	tx, err := conn.Begin(ctx(r))
	if err != nil {
		journeyFail(w, err)
		return
	}
	defer tx.Rollback(ctx(r))
	for _, review := range input.Reviews {
		payload := map[string]any{"journey_id": id(r), "journey": view, "source": "journey", "notes": review.Reason}
		_, err = tx.Exec(ctx(r), `INSERT INTO submissions(id,assignment_id,case_id,student_id,module,payload_json,dimensions_json,suggestions_json,ai_score,teacher_score,status,submitted_at,adjusted_by,adjusted_at,adjustment_reason,journey_instance_id)
   VALUES($1,$2,$3,$4,$5,$6,'[]','[]',NULL,$7,'submitted',$8,$9,$8,$10,$11)
   ON CONFLICT(journey_instance_id,module) WHERE journey_instance_id IS NOT NULL DO UPDATE SET teacher_score=EXCLUDED.teacher_score,adjusted_by=EXCLUDED.adjusted_by,adjusted_at=EXCLUDED.adjusted_at,adjustment_reason=EXCLUDED.adjustment_reason`, newID("submission"), assignment, caseID, student, review.Module, store.JSON(payload), review.Score, now(), fmt.Sprint(user["sub"]), review.Reason, id(r))
		if err != nil {
			journeyFail(w, err)
			return
		}
	}
	_, err = tx.Exec(ctx(r), "INSERT INTO journey_requests VALUES($1,$2,$3)", id(r), input.RequestID, serialized)
	if err == nil {
		_, err = tx.Exec(ctx(r), "INSERT INTO audit_logs(actor_id,action,resource,resource_id,detail_json,created_at) VALUES($1,'review','journey',$2,$3,$4)", fmt.Sprint(user["sub"]), id(r), serialized, now())
	}
	if err == nil {
		err = tx.Commit(ctx(r))
	}
	if err != nil {
		journeyFail(w, err)
		return
	}
	s.writeJourney(w, r, id(r), user)
}
