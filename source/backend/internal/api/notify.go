package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/store"
)

// createNotification 写一条站内通知；自己触发自己的动作不写（避免点赞/评论自刷屏）。
func (a *API) createNotification(to int64, actor int64, typ, title, content, link string) {
	if to <= 0 || to == actor {
		return
	}
	a.writeNotification(to, actor, typ, title, content, link)
}

// createNotificationForce 审核结果的回执：即使审核人就是发起人也要留一条，
// 否则本地自用（一个号既提交又审核）会永远收不到「已处理/已驳回」的回执。
func (a *API) createNotificationForce(to int64, actor int64, typ, title, content, link string) {
	if to <= 0 {
		return
	}
	a.writeNotification(to, actor, typ, title, content, link)
}

func (a *API) writeNotification(to int64, actor int64, typ, title, content, link string) {
	_, err := a.db.Exec(`INSERT INTO notifications(user_id, actor_id, type, title, content, link, is_read, created_at)
		VALUES(?,?,?,?,?,?,0,?)`, to, actor, typ, title, content, link, nowString())
	if err != nil {
		// 通知失败不影响主流程
		return
	}
}

type notificationItem struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	Link        string `json:"link"`
	IsRead      bool   `json:"isRead"`
	CreatedAt   string `json:"createdAt"`
	ActorID     *int64 `json:"actorId"`
	ActorName   string `json:"actorName"`
	ActorAvatar string `json:"actorAvatar"`
}

func (a *API) notificationList(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	page, pageSize, _ := pagination(c, 20)

	var total, unread int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ?`, u.ID).Scan(&total)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`, u.ID).Scan(&unread)

	rows, err := a.db.Query(`SELECT n.id, n.type, n.title, n.content, n.link, n.is_read, n.created_at,
			n.actor_id, COALESCE(u.nickname, ''), COALESCE(u.avatar_url, '')
		FROM notifications n LEFT JOIN users u ON u.id = n.actor_id
		WHERE n.user_id = ? ORDER BY n.id DESC LIMIT ? OFFSET ?`, u.ID, pageSize, (page-1)*pageSize)
	if err != nil {
		a.fail(c, 500, "查询通知失败")
		return
	}
	defer rows.Close()

	list := make([]notificationItem, 0, pageSize)
	for rows.Next() {
		var it notificationItem
		var actor sql.NullInt64
		var read int
		if err := rows.Scan(&it.ID, &it.Type, &it.Title, &it.Content, &it.Link, &read, &it.CreatedAt,
			&actor, &it.ActorName, &it.ActorAvatar); err != nil {
			continue
		}
		it.IsRead = read == 1
		if actor.Valid {
			v := actor.Int64
			it.ActorID = &v
		}
		list = append(list, it)
	}

	a.ok(c, gin.H{"list": list, "total": total, "unread": unread, "page": page, "pageSize": pageSize})
}

// notificationGet GET /notifications/detail/:id —— 消息可以点进去看全文
func (a *API) notificationGet(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	id := atoi64(c.Param("id"))
	var it notificationItem
	var actor sql.NullInt64
	var read int
	err := a.db.QueryRow(`SELECT n.id, n.type, n.title, n.content, n.link, n.is_read, n.created_at,
			n.actor_id, COALESCE(u.nickname, ''), COALESCE(u.avatar_url, '')
		FROM notifications n LEFT JOIN users u ON u.id = n.actor_id
		WHERE n.id = ? AND n.user_id = ?`, id, u.ID).
		Scan(&it.ID, &it.Type, &it.Title, &it.Content, &it.Link, &read, &it.CreatedAt,
			&actor, &it.ActorName, &it.ActorAvatar)
	if err != nil {
		a.fail(c, 404, "消息不存在")
		return
	}
	it.IsRead = read == 1
	if actor.Valid {
		v := actor.Int64
		it.ActorID = &v
	}
	if read == 0 {
		_, _ = a.db.Exec(`UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`, id, u.ID)
		it.IsRead = true
	}
	a.ok(c, it)
}

func (a *API) notificationUnread(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`, u.ID).Scan(&n)
	a.ok(c, gin.H{"count": n})
}

type readNotifyReq struct {
	IDs []int64 `json:"ids"`
	All bool    `json:"all"`
}

func (a *API) notificationRead(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	var req readNotifyReq
	_ = c.ShouldBindJSON(&req)

	var affected int64
	if req.All {
		res, err := a.db.Exec(`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0`, u.ID)
		if err != nil {
			a.fail(c, 500, "操作失败")
			return
		}
		affected, _ = res.RowsAffected()
	} else if len(req.IDs) > 0 {
		parts := make([]string, 0, len(req.IDs))
		args := []any{u.ID}
		for _, id := range req.IDs {
			parts = append(parts, "?")
			args = append(args, id)
		}
		res, err := a.db.Exec(`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND id IN (`+strings.Join(parts, ",")+`)`, args...)
		if err != nil {
			a.fail(c, 500, "操作失败")
			return
		}
		affected, _ = res.RowsAffected()
	} else {
		a.fail(c, 400, "请指定要标记的通知")
		return
	}
	a.ok(c, gin.H{"updated": affected})
}

// ---------- 全站搜索 ----------

func (a *API) globalSearch(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		a.ok(c, gin.H{"q": "", "problems": []any{}, "discussions": []any{}, "users": []any{}})
		return
	}
	like := "%" + q + "%"

	type problemHit struct {
		ID         int64  `json:"id"`
		DisplayID  string `json:"displayId"`
		Title      string `json:"title"`
		Difficulty int    `json:"difficulty"`
	}
	problems := make([]problemHit, 0, 8)
	visCond, visArgs := a.visibleProblemCond("problems", a.currentUser(c))
	searchArgs := append(append([]any{}, visArgs...), like, like)
	if rows, err := a.db.Query(`SELECT id, display_id, title, difficulty FROM problems
		WHERE `+visCond+` AND (display_id LIKE ? OR title LIKE ?) ORDER BY id LIMIT 8`, searchArgs...); err == nil {
		for rows.Next() {
			var p problemHit
			if rows.Scan(&p.ID, &p.DisplayID, &p.Title, &p.Difficulty) == nil {
				problems = append(problems, p)
			}
		}
		rows.Close()
	}

	type discussionHit struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Type      string `json:"type"`
		Author    string `json:"authorName"`
		CreatedAt string `json:"createdAt"`
	}
	discussions := make([]discussionHit, 0, 8)
	if rows, err := a.db.Query(`SELECT d.id, d.title, d.type, COALESCE(u.nickname,''), d.created_at
		FROM discussions d LEFT JOIN users u ON u.id = d.author_id
		WHERE (d.title LIKE ? OR d.content LIKE ?) AND d.status = 'approved'
		ORDER BY d.id DESC LIMIT 8`, like, like); err == nil {
		for rows.Next() {
			var d discussionHit
			if rows.Scan(&d.ID, &d.Title, &d.Type, &d.Author, &d.CreatedAt) == nil {
				discussions = append(discussions, d)
			}
		}
		rows.Close()
	}

	type userHit struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatarUrl"`
		Solved   int    `json:"solvedCount"`
	}
	users := make([]userHit, 0, 8)
	if rows, err := a.db.Query(`SELECT id, username, nickname, avatar_url, solved_count FROM users
		WHERE is_banned = 0 AND (username LIKE ? OR nickname LIKE ?) ORDER BY solved_count DESC LIMIT 8`, like, like); err == nil {
		for rows.Next() {
			var u userHit
			if rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Solved) == nil {
				users = append(users, u)
			}
		}
		rows.Close()
	}

	a.ok(c, gin.H{"q": q, "problems": problems, "discussions": discussions, "users": users})
}

// nowString 统一时间字符串（毫秒精度，和 store.Now 一致）
func nowString() string {
	return store.Now()
}

// brief 截断过长文本，给通知正文用
func brief(s string, n int) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
