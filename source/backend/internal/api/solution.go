package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// adminSolutionList 题解审核列表。status 取 pending / approved / rejected，默认 pending。
func (a *API) adminSolutionList(c *gin.Context) {
	page, pageSize, offset := pagination(c, 20)
	status := strings.TrimSpace(c.DefaultQuery("status", "pending"))
	if status != "pending" && status != "approved" && status != "rejected" && status != "all" {
		status = "pending"
	}

	where := "d.type = 'solution'"
	args := []any{}
	if status != "all" {
		where += " AND d.status = ?"
		args = append(args, status)
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		where += " AND (d.title LIKE ? OR d.content LIKE ?)"
		args = append(args, "%"+kw+"%", "%"+kw+"%")
	}

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM discussions d WHERE `+where, args...).Scan(&total); err != nil {
		a.fail(c, 500, "查询题解失败")
		return
	}

	qargs := append(append([]any{}, args...), pageSize, offset)
	rows, err := a.db.Query(`SELECT d.id, d.problem_id, p.display_id, d.type, d.title, d.content,
			d.author_id, u.nickname, d.status, d.review_note, d.created_at
		FROM discussions d
		JOIN users u ON u.id = d.author_id
		LEFT JOIN problems p ON p.id = d.problem_id
		WHERE `+where+` ORDER BY d.created_at DESC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		a.fail(c, 500, "查询题解失败："+err.Error())
		return
	}
	defer rows.Close()

	list := make([]model.Discussion, 0, pageSize)
	for rows.Next() {
		d := model.Discussion{}
		var pid sql.NullInt64
		var did sql.NullString
		if err := rows.Scan(&d.ID, &pid, &did, &d.Type, &d.Title, &d.Content,
			&d.AuthorID, &d.AuthorName, &d.Status, &d.ReviewNote, &d.CreatedAt); err != nil {
			a.fail(c, 500, "读取题解失败")
			return
		}
		if pid.Valid {
			v := pid.Int64
			d.ProblemID = &v
		}
		d.ProblemDisplayID = did.String
		list = append(list, d)
	}
	a.paged(c, list, total, page, pageSize)
}

type solutionReviewReq struct {
	Action string `json:"action"` // approve | reject
	Note   string `json:"note"`
}

// adminSolutionReview 审核一篇题解，结果通过站内通知回给作者。
func (a *API) adminSolutionReview(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var req solutionReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	status := ""
	switch req.Action {
	case "approve":
		status = "approved"
	case "reject":
		status = "rejected"
	default:
		a.fail(c, 400, "action 只能是 approve 或 reject")
		return
	}

	var authorID int64
	var title string
	var typ string
	if err := a.db.QueryRow(`SELECT author_id, title, type FROM discussions WHERE id = ?`, id).Scan(&authorID, &title, &typ); err != nil {
		a.fail(c, 404, "题解不存在")
		return
	}
	if typ != "solution" {
		a.fail(c, 400, "这篇不是题解")
		return
	}

	if _, err := a.db.Exec(`UPDATE discussions SET status = ?, review_note = ? WHERE id = ?`, status, req.Note, id); err != nil {
		a.fail(c, 500, "审核失败："+err.Error())
		return
	}

	u := a.currentUser(c)
	link := "/discuss/" + itoa(id)
	if status == "approved" {
		// 社区贡献 +8，同一篇题解只算一次（驳回再通过不会重复加）
		_ = a.creditAddOnce(authorID, "community", 8, "题解《"+title+"》通过审核", "solution", id, u.ID)
		a.createNotificationForce(authorID, u.ID, "solution", "题解《"+title+"》已通过审核", "现在其他人在题目页就能看到它了，社区贡献 +8。", link)
	} else {
		msg := "管理员觉得这篇还差点意思，可以改改再提交。"
		if strings.TrimSpace(req.Note) != "" {
			msg = strings.TrimSpace(req.Note)
		}
		a.createNotificationForce(authorID, u.ID, "solution", "题解《"+title+"》被驳回", msg, link)
	}
	a.ok(c, gin.H{"id": id, "status": status, "at": store.Now()})
}
