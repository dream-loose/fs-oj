package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

func (a *API) discussionList(c *gin.Context) {
	u := a.currentUser(c)
	page, pageSize, offset := pagination(c, 10)

	where := []string{"1=1"}
	args := []any{}
	if t := c.Query("type"); t != "" {
		where = append(where, "d.type = ?")
		args = append(args, t)
	}
	if pid := c.Query("problemId"); pid != "" {
		where = append(where, "d.problem_id = ?")
		args = append(args, atoi64(pid))
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		where = append(where, "(d.title LIKE ? OR d.content LIKE ?)")
		args = append(args, "%"+kw+"%", "%"+kw+"%")
	}
	// 比赛进行中的题：它的帖子（尤其题解）对没报名的人不可见，避免提前剧透做法
	now := store.Now()
	if u != nil && u.Role != "admin" {
		where = append(where, `NOT (d.problem_id IS NOT NULL AND EXISTS (
			SELECT 1 FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id
			WHERE cp.problem_id = d.problem_id AND c.start_time <= ? AND c.end_time >= ?
			  AND cp.contest_id NOT IN (SELECT contest_id FROM contest_participants WHERE user_id = ?)))`)
		args = append(args, now, now, u.ID)
	} else if u == nil {
		where = append(where, `NOT (d.problem_id IS NOT NULL AND EXISTS (
			SELECT 1 FROM contest_problems cp JOIN contests c ON c.id = cp.contest_id
			WHERE cp.problem_id = d.problem_id AND c.start_time <= ? AND c.end_time >= ?))`)
		args = append(args, now, now)
	}
	// 所有列表只出审核通过的：待审、被驳回的题解不在任何列表里露头（作者自己也不推上来）。
	// 作者想知道进度就看站内通知，或从通知点进详情页看驳回理由；管理员在后台「题解审核」里看全部。
	where = append(where, "d.status = 'approved'")
	cond := strings.Join(where, " AND ")

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM discussions d WHERE `+cond, args...).Scan(&total); err != nil {
		a.fail(c, 500, "查询帖子失败")
		return
	}

	order := "d.is_pinned DESC, d.created_at DESC"
	if c.Query("sort") == "hot" {
		order = "d.is_pinned DESC, d.like_count DESC, d.created_at DESC"
	}

	qargs := append(append([]any{}, args...), pageSize, offset)
	rows, err := a.db.Query(`SELECT d.id, d.problem_id, p.display_id, d.type, d.title, d.content,
			d.author_id, u.nickname, u.avatar_url, u.role, COALESCE(u.cheat_mark,0),
			d.like_count, d.comment_count, d.view_count,
			d.is_pinned, d.is_locked, d.status, d.review_note, d.created_at
		FROM discussions d
		JOIN users u ON u.id = d.author_id
		LEFT JOIN problems p ON p.id = d.problem_id
		WHERE `+cond+` ORDER BY `+order+` LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		a.fail(c, 500, "查询帖子失败："+err.Error())
		return
	}
	defer rows.Close()

	list := make([]model.Discussion, 0, pageSize)
	for rows.Next() {
		d := model.Discussion{}
		var pid sql.NullInt64
		var displayID sql.NullString
		var pinned, locked, cheat int
		if err := rows.Scan(&d.ID, &pid, &displayID, &d.Type, &d.Title, &d.Content,
			&d.AuthorID, &d.AuthorName, &d.AuthorAvatar, &d.AuthorRole, &cheat,
			&d.LikeCount, &d.CommentCount, &d.ViewCount,
			&pinned, &locked, &d.Status, &d.ReviewNote, &d.CreatedAt); err != nil {
			a.fail(c, 500, "读取帖子失败")
			return
		}
		if pid.Valid {
			v := pid.Int64
			d.ProblemID = &v
		}
		d.ProblemDisplayID = displayID.String
		d.IsPinned = pinned == 1
		d.IsLocked = locked == 1
		d.AuthorCheat = cheat == 1
		list = append(list, d)
	}
	rows.Close()
	ids := make([]int64, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].ID)
	}
	liked := a.likedSet(u, "discussion", ids)
	for i := range list {
		list[i].Liked = liked[list[i].ID]
	}
	a.paged(c, list, total, page, pageSize)
}

func (a *API) discussionDetail(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))

	row := a.db.QueryRow(`SELECT d.id, d.problem_id, p.display_id, d.type, d.title, d.content,
			d.author_id, u.nickname, u.avatar_url, u.role, COALESCE(u.cheat_mark,0),
			d.like_count, d.comment_count, d.view_count,
			d.is_pinned, d.is_locked, d.status, d.review_note, d.created_at
		FROM discussions d
		JOIN users u ON u.id = d.author_id
		LEFT JOIN problems p ON p.id = d.problem_id
		WHERE d.id = ?`, id)

	d := model.Discussion{}
	var pid sql.NullInt64
	var displayID sql.NullString
	var pinned, locked, cheat int
	if err := row.Scan(&d.ID, &pid, &displayID, &d.Type, &d.Title, &d.Content,
		&d.AuthorID, &d.AuthorName, &d.AuthorAvatar, &d.AuthorRole, &cheat,
		&d.LikeCount, &d.CommentCount, &d.ViewCount,
		&pinned, &locked, &d.Status, &d.ReviewNote, &d.CreatedAt); err != nil {
		a.fail(c, 404, "帖子不存在")
		return
	}
	d.AuthorCheat = cheat == 1
	// 被驳回的题解：只有作者本人还能打开（对照驳回理由改写），其他人一律不再展示。
	// 管理员复核全文、删除走后台「题解审核」，那边列表接口单独返回正文。
	// 带 authorId 回去，前端的“已驳回”页才知道该不该给「删除这篇题解」按钮。
	if d.Status == "rejected" && (u == nil || u.ID != d.AuthorID) {
		c.AbortWithStatusJSON(http.StatusGone, gin.H{
			"code":    410,
			"message": "这篇题解已被驳回，不再展示",
			"data":    gin.H{"authorId": d.AuthorID},
		})
		return
	}
	// 待审的题解只有作者和管理员能看（作者要能确认自己写了什么，管理员要复核）
	if d.Status != "" && d.Status != "approved" && (u == nil || (u.ID != d.AuthorID && u.Role != "admin")) {
		a.fail(c, 403, "这篇题解还在审核中")
		return
	}
	if pid.Valid {
		v := pid.Int64
		d.ProblemID = &v
	}
	d.ProblemDisplayID = displayID.String
	d.IsPinned = pinned == 1
	d.IsLocked = locked == 1

	crows, err := a.db.Query(`SELECT cm.id, cm.discussion_id, cm.author_id, u.nickname, COALESCE(u.avatar_url,''), cm.content,
			cm.like_count, cm.parent_id, cm.created_at
		FROM comments cm JOIN users u ON u.id = cm.author_id
		WHERE cm.discussion_id = ? ORDER BY cm.id ASC`, id)
	if err == nil {
		d.Comments = []model.Comment{}
		for crows.Next() {
			cm := model.Comment{}
			var parent sql.NullInt64
			if err := crows.Scan(&cm.ID, &cm.DiscussionID, &cm.AuthorID, &cm.AuthorName, &cm.AuthorAvatar, &cm.Content,
				&cm.LikeCount, &parent, &cm.CreatedAt); err == nil {
				if parent.Valid {
					v := parent.Int64
					cm.ParentID = &v
				}
				d.Comments = append(d.Comments, cm)
			}
		}
		crows.Close()
	}
	// 点赞状态一次查完，不按每行/每条评论逐个查库
	dLiked := a.likedSet(u, "discussion", []int64{d.ID})
	d.Liked = dLiked[d.ID]
	if len(d.Comments) > 0 {
		cids := make([]int64, 0, len(d.Comments))
		for i := range d.Comments {
			cids = append(cids, d.Comments[i].ID)
		}
		liked := a.likedSet(u, "comment", cids)
		for i := range d.Comments {
			d.Comments[i].Liked = liked[d.Comments[i].ID]
		}
	}

	a.ok(c, d)
}

type createDiscussionReq struct {
	ProblemID *int64 `json:"problemId"`
	Type      string `json:"type"`
	Title     string `json:"title" binding:"required"`
	Content   string `json:"content" binding:"required"`
}

func (a *API) createDiscussion(c *gin.Context) {
	u := a.currentUser(c)
	var req createDiscussionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "标题和内容不能为空")
		return
	}
	title := strings.TrimSpace(req.Title)
	if len([]rune(title)) < 3 {
		a.fail(c, 400, "标题至少 3 个字")
		return
	}
	typ := req.Type
	if typ != "solution" && typ != "discussion" {
		typ = "discussion"
	}

	var pid any
	var displayID any
	if req.ProblemID != nil && *req.ProblemID > 0 {
		var did string
		if err := a.db.QueryRow(`SELECT display_id FROM problems WHERE id = ?`, *req.ProblemID).Scan(&did); err != nil {
			a.fail(c, 404, "关联的题目不存在")
			return
		}
		pid = *req.ProblemID
		displayID = did
	}

	// 题解必须挂在具体题目上；普通用户还要先 AC 过这道题（管理员发布官方题解不受限）
	if typ == "solution" {
		if pid == nil {
			a.fail(c, 400, "题解必须关联一道题目")
			return
		}
		if u.Role != "admin" {
			var ok int
			_ = a.db.QueryRow(`SELECT 1 FROM submissions WHERE user_id = ? AND problem_id = ? AND verdict = 'AC' LIMIT 1`,
				u.ID, *req.ProblemID).Scan(&ok)
			if ok != 1 {
				a.fail(c, 403, "题解需先通过对应题")
				return
			}
		}
	}

	// 题解先入待审队列，管理员通过后才出现在题目页；普通讨论贴直接发
	status := "approved"
	if typ == "solution" {
		status = "pending"
	}
	res, err := a.db.Exec(`INSERT INTO discussions(problem_id, type, title, content, author_id, status, created_at)
		VALUES(?,?,?,?,?,?,?)`, pid, typ, title, req.Content, u.ID, status, store.Now())
	if err != nil {
		a.fail(c, 500, "发帖失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()

	a.ok(c, model.Discussion{
		ID:               id,
		ProblemID:        req.ProblemID,
		ProblemDisplayID: asString(displayID),
		Type:             typ,
		Title:            title,
		Content:          req.Content,
		AuthorID:         u.ID,
		AuthorName:       u.Nickname,
		Status:           status,
		CreatedAt:        store.Now(),
	})
}

func (a *API) toggleDiscussionLike(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	a.toggleLike(c, u, "discussion", id, "discussions")
}

func (a *API) toggleCommentLike(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	a.toggleLike(c, u, "comment", id, "comments")
}

func (a *API) toggleLike(c *gin.Context, u *model.User, targetType string, targetID int64, table string) {
	var exists int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE id = ?`, targetID).Scan(&exists); err != nil || exists == 0 {
		a.fail(c, 404, "内容不存在")
		return
	}

	var liked int
	err := a.db.QueryRow(`SELECT id FROM likes WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		u.ID, targetType, targetID).Scan(&liked)

	nowLiked := false
	if err == nil {
		_, _ = a.db.Exec(`DELETE FROM likes WHERE id = ?`, liked)
		_, _ = a.db.Exec(`UPDATE `+table+` SET like_count = MAX(like_count - 1, 0) WHERE id = ?`, targetID)
	} else {
		_, _ = a.db.Exec(`INSERT INTO likes(user_id, target_type, target_id, created_at) VALUES(?,?,?,?)`,
			u.ID, targetType, targetID, store.Now())
		_, _ = a.db.Exec(`UPDATE `+table+` SET like_count = like_count + 1 WHERE id = ?`, targetID)
		nowLiked = true
		if targetType == "discussion" {
			var title string
			var author int64
			if err := a.db.QueryRow(`SELECT title, author_id FROM discussions WHERE id = ?`, targetID).Scan(&title, &author); err == nil {
				a.createNotification(author, u.ID, "like", title, "赞了你的帖子", fmt.Sprintf("/discuss/%d", targetID))
			}
		}
	}

	var count int
	_ = a.db.QueryRow(`SELECT like_count FROM `+table+` WHERE id = ?`, targetID).Scan(&count)
	a.ok(c, gin.H{"liked": nowLiked, "likeCount": count})
}

func (a *API) viewDiscussion(c *gin.Context) {
	id := atoi64(c.Param("id"))
	_, _ = a.db.Exec(`UPDATE discussions SET view_count = view_count + 1 WHERE id = ?`, id)
	a.ok(c, true)
}

type createCommentReq struct {
	Content  string `json:"content" binding:"required"`
	ParentID *int64 `json:"parentId"`
}

func (a *API) createComment(c *gin.Context) {
	u := a.currentUser(c)
	id := atoi64(c.Param("id"))
	var req createCommentReq
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Content) == "" {
		a.fail(c, 400, "评论内容不能为空")
		return
	}

	var locked int
	if err := a.db.QueryRow(`SELECT is_locked FROM discussions WHERE id = ?`, id).Scan(&locked); err != nil {
		a.fail(c, 404, "帖子不存在")
		return
	}
	if locked == 1 {
		a.fail(c, 403, "该帖子已锁定，无法评论")
		return
	}

	var parent any
	if req.ParentID != nil && *req.ParentID > 0 {
		parent = *req.ParentID
	}
	res, err := a.db.Exec(`INSERT INTO comments(discussion_id, author_id, parent_id, content, created_at)
		VALUES(?,?,?,?,?)`, id, u.ID, parent, strings.TrimSpace(req.Content), store.Now())
	if err != nil {
		a.fail(c, 500, "评论失败："+err.Error())
		return
	}
	cid, _ := res.LastInsertId()
	_, _ = a.db.Exec(`UPDATE discussions SET comment_count = comment_count + 1 WHERE id = ?`, id)

	// 通知：楼主 +（如果回复的是某条评论）被回复的人
	var discTitle string
	var discAuthor int64
	_ = a.db.QueryRow(`SELECT title, author_id FROM discussions WHERE id = ?`, id).Scan(&discTitle, &discAuthor)
	excerpt := brief(strings.TrimSpace(req.Content), 60)
	a.createNotification(discAuthor, u.ID, "comment", discTitle, excerpt, fmt.Sprintf("/discuss/%d", id))
	if req.ParentID != nil && *req.ParentID > 0 {
		var parentAuthor int64
		if err := a.db.QueryRow(`SELECT author_id FROM comments WHERE id = ?`, *req.ParentID).Scan(&parentAuthor); err == nil {
			a.createNotification(parentAuthor, u.ID, "reply", "回复了你在《"+discTitle+"》下的评论", excerpt, fmt.Sprintf("/discuss/%d", id))
		}
	}

	a.ok(c, model.Comment{
		ID:           cid,
		DiscussionID: id,
		AuthorID:     u.ID,
		AuthorName:   u.Nickname,
		AuthorAvatar: u.AvatarURL,
		Content:      strings.TrimSpace(req.Content),
		ParentID:     req.ParentID,
		CreatedAt:    store.Now(),
	})
}

// likedSet 一次查出当前用户对一批目标（帖子/评论）的点赞状态
func (a *API) likedSet(u *model.User, targetType string, ids []int64) map[int64]bool {
	out := make(map[int64]bool, len(ids))
	if u == nil || len(ids) == 0 {
		return out
	}
	args := make([]any, 0, len(ids)+2)
	args = append(args, u.ID, targetType)
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := a.db.Query(`SELECT target_id FROM likes
		WHERE user_id = ? AND target_type = ? AND target_id IN (`+placeholders(len(ids))+`)`, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			out[id] = true
		}
	}
	return out
}

func (a *API) isLiked(u *model.User, targetType string, targetID int64) bool {
	if u == nil {
		return false
	}
	var n int
	err := a.db.QueryRow(`SELECT COUNT(*) FROM likes WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		u.ID, targetType, targetID).Scan(&n)
	return err == nil && n > 0
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// deleteDiscussion 删除一篇帖子/题解：作者删自己的，管理员删任何一篇。
// 题解如果已经通过审核并加过社区贡献 +8，删除时撤回这 8 分（补一条反向记录，留痕）。
func (a *API) deleteDiscussion(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	id := atoi64(c.Param("id"))

	var authorID int64
	var typ, status, title string
	err := a.db.QueryRow(`SELECT author_id, type, status, title FROM discussions WHERE id = ?`, id).
		Scan(&authorID, &typ, &status, &title)
	if err != nil {
		a.fail(c, 404, "内容不存在")
		return
	}
	if u.ID != authorID && u.Role != "admin" {
		a.fail(c, 403, "只能删除自己发布的内容")
		return
	}

	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	defer tx.Rollback()
	// 评论的点赞、评论本身、帖子的点赞，最后删帖子
	if _, err := tx.Exec(`DELETE FROM likes WHERE target_type = 'comment'
		AND target_id IN (SELECT id FROM comments WHERE discussion_id = ?)`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	if _, err := tx.Exec(`DELETE FROM comments WHERE discussion_id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	if _, err := tx.Exec(`DELETE FROM likes WHERE target_type = 'discussion' AND target_id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	if _, err := tx.Exec(`DELETE FROM discussions WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}

	// 通过审核的题解被删：撤回当年加的社区贡献，明细里写清楚原因
	if typ == "solution" && status == "approved" {
		_ = a.creditAdd(authorID, "community", -8, "题解《"+title+"》被删除，退回社区贡献", "solution", id, u.ID)
	}
	a.ok(c, gin.H{"id": id})
}
