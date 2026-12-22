package httpapi

import (
	"encoding/json"
	"net/http"
	"rehab-platform/server/internal/auth"
)

// Copy the prefix only, retaining the state just before the selected student turn.
func (s *Server) rehearse(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var in struct {
		Submission string
		Turn       int
	}
	if body(r, &in) != nil || in.Turn < 1 {
		fail(w, 422, "turn", "请选择重练轮次")
		return
	}
	student := auth.StudentID(user)
	c := ctx(r)
	tx, err := s.store.DB.Begin(c)
	if err != nil {
		fail(w, 500, "db", "无法创建重练")
		return
	}
	defer tx.Rollback(c)
	var source, caseID string
	err = tx.QueryRow(c, `SELECT i.id,i.case_id FROM submissions s JOIN inquiry_sessions i ON i.id=s.inquiry_session_id
 JOIN cases ca ON ca.id=i.case_id WHERE s.id=$1 AND s.student_id=$2 AND i.student_id=$2 AND i.exam_assignment_id IS NULL AND ca.status='published'`, in.Submission, student).Scan(&source, &caseID)
	if err != nil {
		fail(w, 403, "practice_only", "仅可重练本人的非考站问诊，且病例需在架")
		return
	}
	type row struct {
		id, role, text, at    string
		q, reaction, snapshot *string
	}
	rows, err := tx.Query(c, `SELECT m.id,m.role,m.content,m.created_at,t.question_id,t.reaction_json,t.snapshot
 FROM inquiry_messages m LEFT JOIN inquiry_reactions t ON t.reply_id=m.id WHERE m.session_id=$1 ORDER BY m.created_at,m.id`, source)
	if err != nil {
		fail(w, 500, "db", "读取重练记录失败")
		return
	}
	var prefix []row
	cutoff, round := -1, 0
	positions := map[string]int{}
	for rows.Next() {
		var v row
		if err = rows.Scan(&v.id, &v.role, &v.text, &v.at, &v.q, &v.reaction, &v.snapshot); err != nil {
			break
		}
		if v.role != "user" {
			round++
			if round == in.Turn && v.q != nil {
				if n, found := positions[*v.q]; found {
					cutoff = n
				}
				break
			}
		}
		positions[v.id] = len(prefix)
		prefix = append(prefix, v)
	}
	rows.Close()
	if err != nil || rows.Err() != nil || cutoff < 0 {
		fail(w, 422, "turn", "无法定位该轮问诊")
		return
	}
	prefix = prefix[:cutoff]
	var saved struct {
		Memory   json.RawMessage
		Guidance json.RawMessage
	}
	saved.Memory = json.RawMessage("{}")
	saved.Guidance = json.RawMessage("{}")
	for j := len(prefix) - 1; j >= 0; j-- {
		v := prefix[j]
		if v.role == "user" {
			continue
		}
		if v.snapshot == nil || json.Unmarshal([]byte(*v.snapshot), &saved) != nil {
			fail(w, 422, "legacy", "该轮之前没有保存状态，请从第一轮开始")
			return
		}
		break
	}
	id := newID("inquiry")
	_, err = tx.Exec(c, `INSERT INTO inquiry_sessions(id,case_id,student_id,status,started_at,guidance_json,context_json,origin_id,origin_turn) VALUES($1,$2,$3,'active',$4,$5,$6,$7,$8)`, id, caseID, student, now(), string(saved.Guidance), string(saved.Memory), in.Submission, in.Turn)
	ids := map[string]string{}
	for _, v := range prefix {
		if err != nil {
			break
		}
		ids[v.id] = newID("msg")
		_, err = tx.Exec(c, "INSERT INTO inquiry_messages VALUES($1,$2,$3,$4,$5)", ids[v.id], id, v.role, v.text, v.at)
		if err == nil && v.q != nil && v.reaction != nil {
			_, err = tx.Exec(c, "INSERT INTO inquiry_reactions(reply_id,question_id,reaction_json,snapshot) VALUES($1,$2,$3,$4)", ids[v.id], ids[*v.q], *v.reaction, v.snapshot)
		}
	}
	if err != nil || tx.Commit(c) != nil {
		fail(w, 500, "db", "创建重练失败，原记录已保留")
		return
	}
	ok(w, map[string]any{"id": id})
}
