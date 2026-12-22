package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func intQuery(r *http.Request, key string, fallback int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return fallback
	}
	return n
}

type notificationWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func notifyUser(c context.Context, db notificationWriter, recipient, kind, title, content, link, event string) error {
	_, err := db.Exec(c, `INSERT INTO notifications(id,recipient_id,kind,title,content,link,event_key)
 SELECT $1,id,$3,$4,$5,$6,$7 FROM users WHERE id=$2 ON CONFLICT(recipient_id,event_key) DO NOTHING`,
		newID("notice"), recipient, kind, title, content, link, event)
	return err
}
func notifyStudent(c context.Context, db notificationWriter, student, kind, title, content, link, event string) error {
	_, err := db.Exec(c, `INSERT INTO notifications(id,recipient_id,kind,title,content,link,event_key)
 SELECT $1||id,id,$3,$4,$5,$6,$7 FROM users WHERE student_id=$2 AND role='student'
 ON CONFLICT(recipient_id,event_key) DO NOTHING`, newID("notice"), student, kind, title, content, link, event)
	return err
}
func notifyClasses(c context.Context, db notificationWriter, classes []string, kind, title, content, link, event string) error {
	_, err := db.Exec(c, `INSERT INTO notifications(id,recipient_id,kind,title,content,link,event_key)
 SELECT $1||u.id,u.id,$3,$4,$5,$6,$7 FROM users u JOIN students st ON st.id=u.student_id
 WHERE st.class_id=ANY($2) AND st.status='active' AND u.role='student'
 ON CONFLICT(recipient_id,event_key) DO NOTHING`, newID("notice"), classes, kind, title, content, link, event)
	return err
}
func (s *Server) notifications(w http.ResponseWriter, r *http.Request, user map[string]any) {
	uid := fmt.Sprint(user["sub"])
	var unread int
	if err := s.store.DB.QueryRow(ctx(r), `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND read_at IS NULL`, uid).Scan(&unread); err != nil {
		fail(w, 500, "database_error", "读取消息失败")
		return
	}
	if r.URL.Query().Get("summary") == "1" {
		ok(w, map[string]any{"unread": unread})
		return
	}
	offset := max(0, intQuery(r, "offset", 0))
	rows, err := s.store.DB.Query(ctx(r), `SELECT id,kind,title,content,link,created_at,read_at FROM notifications
 WHERE recipient_id=$1 AND ($2=false OR read_at IS NULL) ORDER BY created_at DESC,id DESC LIMIT 50 OFFSET $3`, uid, r.URL.Query().Get("unread") == "1", offset)
	if err != nil {
		fail(w, 500, "database_error", "读取消息失败")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, kind, title, content, link string
		var at time.Time
		var read *time.Time
		if rows.Scan(&id, &kind, &title, &content, &link, &at, &read) != nil {
			fail(w, 500, "database_error", "读取消息失败")
			return
		}
		items = append(items, map[string]any{"id": id, "kind": kind, "title": title, "content": content, "link": link, "created_at": at, "read_at": read})
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "读取消息失败")
		return
	}
	ok(w, map[string]any{"items": items, "unread": unread, "has_more": len(items) == 50})
}
func (s *Server) readNotification(w http.ResponseWriter, r *http.Request, user map[string]any) {
	target := id(r)
	result, err := s.store.DB.Exec(ctx(r), `UPDATE notifications SET read_at=COALESCE(read_at,clock_timestamp()) WHERE recipient_id=$1 AND ($2='all' OR id=$2)`, fmt.Sprint(user["sub"]), target)
	if err != nil {
		fail(w, 500, "database_error", "标记已读失败")
		return
	}
	if target != "all" && result.RowsAffected() == 0 {
		fail(w, 404, "not_found", "消息不存在")
		return
	}
	ok(w, map[string]bool{"read": true})
}
func (s *Server) createAnnouncement(w http.ResponseWriter, r *http.Request, user map[string]any) {
	var in struct {
		Title    string   `json:"title"`
		Content  string   `json:"content"`
		ClassIDs []string `json:"class_ids"`
	}
	if body(r, &in) != nil || strings.TrimSpace(in.Title) == "" || len([]rune(in.Title)) > 100 || strings.TrimSpace(in.Content) == "" || len([]rune(in.Content)) > 5000 || len(in.ClassIDs) == 0 || len(in.ClassIDs) > 100 {
		fail(w, 422, "validation_error", "请填写标题、正文并选择班级，标题最多100字，正文最多5000字")
		return
	}
	tx, err := s.store.DB.Begin(ctx(r))
	if err != nil {
		fail(w, 500, "database_error", "发布失败")
		return
	}
	defer tx.Rollback(ctx(r))
	for _, class := range in.ClassIDs {
		var valid bool
		if tx.QueryRow(ctx(r), `SELECT EXISTS(SELECT 1 FROM classes c JOIN semesters se ON se.id=c.semester_id WHERE c.id=$1 AND c.is_archived=0 AND se.is_archived=0)`, class).Scan(&valid) != nil || !valid {
			fail(w, 422, "class_invalid", "请选择未归档的班级")
			return
		}
	}
	aid := newID("announcement")
	_, err = tx.Exec(ctx(r), `INSERT INTO announcements(id,title,content,author_id,class_ids) VALUES($1,$2,$3,$4,$5)`, aid, strings.TrimSpace(in.Title), strings.TrimSpace(in.Content), fmt.Sprint(user["sub"]), in.ClassIDs)
	if err == nil {
		err = notifyClasses(ctx(r), tx, in.ClassIDs, "announcement", in.Title, in.Content, "/student/notifications", aid)
	}
	if err != nil || tx.Commit(ctx(r)) != nil {
		fail(w, 500, "database_error", "发布失败，请重试")
		return
	}
	ok(w, map[string]string{"id": aid})
}
func (s *Server) announcements(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	rows, err := s.store.DB.Query(ctx(r), `SELECT a.id,a.title,a.content,a.class_ids,a.created_at,u.display_name FROM announcements a JOIN users u ON u.id=a.author_id ORDER BY a.created_at DESC LIMIT 100`)
	if err != nil {
		fail(w, 500, "database_error", "读取公告失败")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, content, author string
		var classes []string
		var at time.Time
		if rows.Scan(&id, &title, &content, &classes, &at, &author) != nil {
			fail(w, 500, "database_error", "读取公告失败")
			return
		}
		items = append(items, map[string]any{"id": id, "title": title, "content": content, "class_ids": classes, "created_at": at, "author": author})
	}
	if rows.Err() != nil {
		fail(w, 500, "database_error", "读取公告失败")
		return
	}
	ok(w, items)
}
