package api

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// attachMyFavorite 给单道题补上「我收藏了没」
func (a *API) attachMyFavorite(p *model.Problem, userID int64) {
	if userID == 0 {
		return
	}
	var n int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id = ? AND problem_id = ?`, userID, p.ID).Scan(&n); err == nil {
		p.MyFavorite = n > 0
	}
}

// attachMyFavorites 给一页题目批量补收藏状态（一条 SQL 解决，避免 N+1）
func (a *API) attachMyFavorites(list []model.Problem, userID int64) {
	if userID == 0 || len(list) == 0 {
		return
	}
	ids := make([]any, 0, len(list)+1)
	ids = append(ids, userID)
	ph := ""
	for i := range list {
		if i > 0 {
			ph += ","
		}
		ph += "?"
		ids = append(ids, list[i].ID)
	}
	rows, err := a.db.Query(`SELECT problem_id FROM favorites WHERE user_id = ? AND problem_id IN (`+ph+`)`, ids...)
	if err != nil {
		return
	}
	defer rows.Close()
	marked := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			marked[id] = true
		}
	}
	for i := range list {
		list[i].MyFavorite = marked[list[i].ID]
	}
}

// POST /problems/:displayId/favorite  收藏 / 取消收藏（幂等切换）
func (a *API) toggleFavorite(c *gin.Context) {
	u := a.currentUser(c)
	p, err := a.loadProblem(c.Param("displayId"))
	if err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}

	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id = ? AND problem_id = ?`, u.ID, p.ID).Scan(&n)
	if n > 0 {
		if _, err := a.db.Exec(`DELETE FROM favorites WHERE user_id = ? AND problem_id = ?`, u.ID, p.ID); err != nil {
			a.fail(c, 500, "取消收藏失败")
			return
		}
		a.ok(c, gin.H{"favorited": false, "count": a.favoriteCount(p.ID)})
		return
	}

	if _, err := a.db.Exec(`INSERT INTO favorites(user_id, problem_id, created_at) VALUES(?,?,?)`, u.ID, p.ID, store.Now()); err != nil {
		a.fail(c, 500, "收藏失败："+err.Error())
		return
	}
	a.ok(c, gin.H{"favorited": true, "count": a.favoriteCount(p.ID)})
}

func (a *API) favoriteCount(problemID int64) int {
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE problem_id = ?`, problemID).Scan(&n)
	return n
}

// GET /users/me/favorites  我收藏的题目（分页）
func (a *API) myFavorites(c *gin.Context) {
	u := a.currentUser(c)
	page, pageSize, offset := pagination(c, 20)

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id = ?`, u.ID).Scan(&total); err != nil {
		a.fail(c, 500, "读取收藏失败")
		return
	}

	rows, err := a.db.Query(`SELECT problem_id, created_at FROM favorites WHERE user_id = ?
		ORDER BY created_at DESC, problem_id DESC LIMIT ? OFFSET ?`, u.ID, pageSize, offset)
	if err != nil {
		a.fail(c, 500, "读取收藏失败")
		return
	}
	type fav struct {
		id int64
		at string
	}
	favs := make([]fav, 0, pageSize)
	for rows.Next() {
		var f fav
		if err := rows.Scan(&f.id, &f.at); err == nil {
			favs = append(favs, f)
		}
	}
	rows.Close()

	list := make([]model.Problem, 0, len(favs))
	for _, f := range favs {
		row := a.db.QueryRow(`SELECT `+problemColumns+` FROM problems WHERE id = ?`, f.id)
		p, err := scanProblem(row)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			a.fail(c, 500, "读取题目失败")
			return
		}
		p.MyFavorite = true
		p.MyStatus = "none"
		a.attachTags(p)
		a.attachMyStatus(p, u.ID)
		list = append(list, *p)
	}
	a.paged(c, list, total, page, pageSize)
}
