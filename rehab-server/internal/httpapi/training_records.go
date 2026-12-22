package httpapi

import (
	"encoding/json"
	"net/http"
	"rehab-platform/server/internal/auth"
	"rehab-platform/server/internal/store"
	"strings"
	"time"
)

func (s *Server) saveTrainingQuestion(w http.ResponseWriter, r *http.Request, user map[string]any, in trainingQuestionRequest, q trainingQuestion) {
	key := newID("training")
	_, err := s.store.DB.Exec(ctx(r), `INSERT INTO training_records(id,student_id,module,topic,question_json) VALUES($1,$2,$3,$4,$5)`, key, auth.StudentID(user), in.Module, strings.TrimSpace(in.Topic), store.JSON(q))
	if err != nil {
		fail(w, 500, "database_error", "题目保存失败，请重试")
		return
	}
	ok(w, map[string]any{"id": key, "module": in.Module, "topic": in.Topic, "stem": q.Stem, "options": q.Options})
}
func (s *Server) trainingRecords(w http.ResponseWriter, r *http.Request, user map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), `SELECT t.id,t.module,t.topic,t.question_json,t.favorite,t.mastered,t.created_at,
 (SELECT count(*) FROM training_attempts a WHERE a.record_id=t.id),
 (SELECT count(*) FROM training_attempts a WHERE a.record_id=t.id AND NOT a.correct),
 (SELECT a.correct FROM training_attempts a WHERE a.record_id=t.id ORDER BY a.created_at DESC,a.id DESC LIMIT 1)
 FROM training_records t WHERE t.student_id=$1
 AND ($2='' OR t.module=$2) AND ($3=false OR t.favorite)
 AND ($4=false OR (NOT t.mastered AND EXISTS(SELECT 1 FROM training_attempts a WHERE a.record_id=t.id AND NOT a.correct)))
 ORDER BY t.created_at DESC,t.id DESC LIMIT 50 OFFSET $5`, auth.StudentID(user), r.URL.Query().Get("module"), r.URL.Query().Get("favorite") == "1", r.URL.Query().Get("wrong") == "1", max(0, intQuery(r, "offset", 0)))
	if err != nil {
		fail(w, 500, "database_error", "读取训练记录失败")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, module, topic, raw string
		var favorite, mastered bool
		var at time.Time
		var attempts, wrong int
		var correct *bool
		var q trainingQuestion
		if rows.Scan(&id, &module, &topic, &raw, &favorite, &mastered, &at, &attempts, &wrong, &correct) != nil || json.Unmarshal([]byte(raw), &q) != nil {
			fail(w, 500, "database_error", "读取训练记录失败")
			return
		}
		items = append(items, map[string]any{"id": id, "module": module, "topic": topic, "stem": q.Stem, "options": q.Options, "favorite": favorite, "mastered": mastered, "created_at": at, "attempts": attempts, "wrong_attempts": wrong, "last_correct": correct})
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "读取训练记录失败")
		return
	}
	ok(w, map[string]any{"items": items, "has_more": len(items) == 50})
}
func (s *Server) trainingRecord(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var raw, module, topic string
	var favorite, mastered bool
	if s.store.DB.QueryRow(ctx(r), `SELECT question_json,module,topic,favorite,mastered FROM training_records WHERE id=$1 AND student_id=$2`, id(r), auth.StudentID(user)).Scan(&raw, &module, &topic, &favorite, &mastered) != nil {
		fail(w, 404, "not_found", "题目不存在")
		return
	}
	var q trainingQuestion
	if json.Unmarshal([]byte(raw), &q) != nil {
		fail(w, 500, "database_error", "题目读取失败")
		return
	}
	rows, err := s.store.DB.Query(ctx(r), `SELECT id,choice,correct,created_at FROM training_attempts WHERE record_id=$1 ORDER BY created_at DESC,id DESC LIMIT 100`, id(r))
	if err != nil {
		fail(w, 500, "database_error", "读取答题历史失败")
		return
	}
	defer rows.Close()
	history := []map[string]any{}
	for rows.Next() {
		var aid string
		var choice int
		var correct bool
		var at time.Time
		if rows.Scan(&aid, &choice, &correct, &at) != nil {
			fail(w, 500, "database_error", "读取答题历史失败")
			return
		}
		history = append(history, map[string]any{"id": aid, "choice": choice, "correct": correct, "created_at": at})
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "读取答题历史失败")
		return
	}
	result := map[string]any{"id": id(r), "module": module, "topic": topic, "stem": q.Stem, "options": q.Options, "favorite": favorite, "mastered": mastered, "history": history}
	if len(history) > 0 {
		result["answer_index"] = q.AnswerIndex
		result["explanation"] = q.Explanation
	}
	ok(w, result)
}
func (s *Server) answerTraining(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var in struct {
		Choice    *int   `json:"choice"`
		RequestID string `json:"request_id"`
	}
	if body(r, &in) != nil || in.Choice == nil || *in.Choice < 0 || *in.Choice > 3 || len(in.RequestID) < 8 || len(in.RequestID) > 120 {
		fail(w, 422, "validation_error", "请选择答案")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "保存失败")
		return
	}
	defer tx.Rollback(ctx(r))
	var raw string
	if tx.QueryRow(ctx(r), `SELECT question_json FROM training_records WHERE id=$1 AND student_id=$2 FOR UPDATE`, id(r), auth.StudentID(user)).Scan(&raw) != nil {
		fail(w, 404, "not_found", "题目不存在")
		return
	}
	var q trainingQuestion
	if json.Unmarshal([]byte(raw), &q) != nil || !q.valid() {
		fail(w, 500, "database_error", "题目数据异常")
		return
	}
	correct := *in.Choice == *q.AnswerIndex
	// The record-scoped request key makes network retries idempotent.
	attempt := id(r) + "." + in.RequestID
	inserted, err := tx.Exec(ctx(r), `INSERT INTO training_attempts(id,record_id,choice,correct) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO NOTHING`, attempt, id(r), *in.Choice, correct)
	if err != nil {
		fail(w, 500, "database_error", "保存答题失败")
		return
	}
	var saved int
	if tx.QueryRow(ctx(r), `SELECT choice FROM training_attempts WHERE id=$1`, attempt).Scan(&saved) != nil || saved != *in.Choice {
		fail(w, 409, "conflict", "本次答案已提交，请重新开始练习")
		return
	}
	if !correct && inserted.RowsAffected() > 0 {
		_, err = tx.Exec(ctx(r), `UPDATE training_records SET mastered=false WHERE id=$1`, id(r))
	}
	if err != nil || tx.Commit(ctx(r)) != nil {
		fail(w, 500, "database_error", "保存答题失败")
		return
	}
	ok(w, map[string]any{"correct": correct, "choice": saved, "answer_index": *q.AnswerIndex, "explanation": q.Explanation})
}
func (s *Server) updateTraining(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var in struct {
		Favorite *bool `json:"favorite"`
		Mastered *bool `json:"mastered"`
	}
	if body(r, &in) != nil || (in.Favorite == nil && in.Mastered == nil) {
		fail(w, 422, "validation_error", "请选择要更新的状态")
		return
	}
	result, err := s.store.DB.Exec(ctx(r), `UPDATE training_records SET favorite=COALESCE($3,favorite),mastered=COALESCE($4,mastered) WHERE id=$1 AND student_id=$2`, id(r), auth.StudentID(user), in.Favorite, in.Mastered)
	if err != nil {
		fail(w, 500, "database_error", "更新失败")
		return
	}
	if result.RowsAffected() == 0 {
		fail(w, 404, "not_found", "题目不存在")
		return
	}
	ok(w, map[string]bool{"updated": true})
}
