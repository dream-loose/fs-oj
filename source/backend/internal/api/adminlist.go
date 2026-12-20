package api

import "github.com/gin-gonic/gin"

// GET /admins —— 首页「本站公告」里展示管理团队
func (a *API) publicAdminList(c *gin.Context) {
	rows, err := a.db.Query(`SELECT id, username, nickname, avatar_url FROM users
		WHERE role = 'admin' ORDER BY is_super DESC, id LIMIT 20`)
	if err != nil {
		a.fail(c, 500, "读取管理名单失败")
		return
	}
	defer rows.Close()
	type u struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatarUrl"`
	}
	list := make([]u, 0, 4)
	for rows.Next() {
		var x u
		if err := rows.Scan(&x.ID, &x.Username, &x.Nickname, &x.Avatar); err == nil {
			list = append(list, x)
		}
	}
	a.ok(c, list)
}

// POST /admin/discussions/:id/pin {pinned} —— 管理员把帖子顶到讨论区/首页（当公告用）
func (a *API) adminPinDiscussion(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var body struct {
		Pinned bool `json:"pinned"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	var exists int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM discussions WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		a.fail(c, 404, "帖子不存在")
		return
	}
	if _, err := a.db.Exec(`UPDATE discussions SET is_pinned = ? WHERE id = ?`, boolToInt(body.Pinned), id); err != nil {
		a.fail(c, 500, "操作失败")
		return
	}
	a.ok(c, gin.H{"id": id, "isPinned": body.Pinned})
}
