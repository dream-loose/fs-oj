package api

import (
	"database/sql"
	"errors"
	"strings"

	"fs-oj/backend/internal/model"

	"github.com/gin-gonic/gin"
)

// 训练题单：题库里的题按顺序组卷，后台可增删改。

type trainingList struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Intro    string `json:"intro"`
	Accent   string `json:"accent"`
	Sort     int    `json:"sort"`
	IsPublic bool   `json:"isPublic"`
	Total    int    `json:"total"`
	Solved   int    `json:"solved"`
	// 归属与可见性：ownerTeamId > 0 是团队题单；visibility 是给人看的明确值
	OwnerTeamID int64  `json:"ownerTeamId"`
	TeamName    string `json:"teamName,omitempty"`
	Visibility  string `json:"visibility"`
}

type trainingItem struct {
	ID         int64  `json:"id"`
	ProblemID  int64  `json:"problemId"`
	DisplayID  string `json:"displayId"`
	Title      string `json:"title"`
	Difficulty int    `json:"difficulty"`
	Submit     int    `json:"submitCount"`
	Accept     int    `json:"acceptCount"`
	Note       string `json:"note"`
	MyStatus   string `json:"myStatus"`
}

func (a *API) loadTraining(id int64) (*trainingList, error) {
	var t trainingList
	var pub int
	err := a.db.QueryRow(`SELECT t.id, t.slug, t.title, t.intro, t.accent, t.sort, t.is_public,
		       t.owner_team_id, COALESCE(tm.name, '')
		FROM training_lists t LEFT JOIN teams tm ON tm.id = t.owner_team_id
		WHERE t.id = ?`, id).
		Scan(&t.ID, &t.Slug, &t.Title, &t.Intro, &t.Accent, &t.Sort, &pub, &t.OwnerTeamID, &t.TeamName)
	if err != nil {
		return nil, err
	}
	t.IsPublic = pub == 1
	t.Visibility = listVisibility(t.OwnerTeamID, t.IsPublic)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM training_items WHERE list_id = ?`, id).Scan(&t.Total)
	return &t, nil
}

// trainingListAll 列出题单；onlyPublic 为 true 时隐藏未公开的
func (a *API) trainingListAll(userID int64, onlyPublic bool) ([]trainingList, error) {
	where := "WHERE t.kind = 'normal'"
	if onlyPublic {
		// 公开题单：官方的 + 团队主动公开的
		where = "WHERE t.is_public = 1 AND t.kind = 'normal'"
	}
	rows, err := a.db.Query(`
		SELECT t.id, t.slug, t.title, t.intro, t.accent, t.sort, t.is_public,
		       (SELECT COUNT(*) FROM training_items ti WHERE ti.list_id = t.id) AS total,
		       (SELECT COUNT(*) FROM training_items ti
		          JOIN user_problem_status ups ON ups.problem_id = ti.problem_id AND ups.user_id = ? AND ups.status = 'solved'
		         WHERE ti.list_id = t.id) AS solved,
		       t.owner_team_id, COALESCE(tm.name, '')
		FROM training_lists t LEFT JOIN teams tm ON tm.id = t.owner_team_id `+where+`
		ORDER BY t.sort, t.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]trainingList, 0, 8)
	for rows.Next() {
		var t trainingList
		var pub int
		if err := rows.Scan(&t.ID, &t.Slug, &t.Title, &t.Intro, &t.Accent, &t.Sort, &pub,
			&t.Total, &t.Solved, &t.OwnerTeamID, &t.TeamName); err == nil {
			t.IsPublic = pub == 1
			t.Visibility = listVisibility(t.OwnerTeamID, t.IsPublic)
			list = append(list, t)
		}
	}
	return list, nil
}

func (a *API) trainingItemsOf(listID, userID int64) ([]trainingItem, error) {
	rows, err := a.db.Query(`
		SELECT ti.id, p.id, p.display_id, p.title, p.difficulty, p.submit_count, p.accept_count, ti.note,
		       COALESCE(ups.status, 'none')
		FROM training_items ti
		JOIN problems p ON p.id = ti.problem_id
		LEFT JOIN user_problem_status ups ON ups.problem_id = p.id AND ups.user_id = ?
		WHERE ti.list_id = ?
		ORDER BY ti.idx, ti.id`, userID, listID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]trainingItem, 0, 16)
	for rows.Next() {
		var it trainingItem
		if err := rows.Scan(&it.ID, &it.ProblemID, &it.DisplayID, &it.Title, &it.Difficulty,
			&it.Submit, &it.Accept, &it.Note, &it.MyStatus); err == nil {
			items = append(items, it)
		}
	}
	return items, nil
}

// trainingItemsFor 前台用：只返回当前用户真能看到的题。
// 团队公开题单里若混了「仅团队可见」的题，局外人就不会看到那一行，也不会泄露标题。
func (a *API) trainingItemsFor(listID int64, u *model.User) ([]trainingItem, error) {
	var uid int64
	if u != nil {
		uid = u.ID
	}
	cond, condArgs := a.visibleProblemCond("p", u)
	args := append([]any{uid, listID}, condArgs...)
	rows, err := a.db.Query(`
		SELECT ti.id, p.id, p.display_id, p.title, p.difficulty, p.submit_count, p.accept_count, ti.note,
		       COALESCE(ups.status, 'none')
		FROM training_items ti
		JOIN problems p ON p.id = ti.problem_id
		LEFT JOIN user_problem_status ups ON ups.problem_id = p.id AND ups.user_id = ?
		WHERE ti.list_id = ? AND `+cond+`
		ORDER BY ti.idx, ti.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]trainingItem, 0, 16)
	for rows.Next() {
		var it trainingItem
		if err := rows.Scan(&it.ID, &it.ProblemID, &it.DisplayID, &it.Title, &it.Difficulty,
			&it.Submit, &it.Accept, &it.Note, &it.MyStatus); err == nil {
			items = append(items, it)
		}
	}
	return items, nil
}

/* --------------------------- 前台 --------------------------- */

func (a *API) trainingList(c *gin.Context) {
	var uid int64
	if u := a.currentUser(c); u != nil {
		uid = u.ID
	}
	list, err := a.trainingListAll(uid, true)
	if err != nil {
		a.fail(c, 500, "查询题单失败")
		return
	}
	a.ok(c, list)
}

func (a *API) trainingDetail(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	var id int64
	var pub int
	err := a.db.QueryRow(`SELECT id, is_public FROM training_lists WHERE slug = ?`, slug).Scan(&id, &pub)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 404, "题单不存在")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	u := a.currentUser(c)
	if pub == 0 && (u == nil || u.Role != "admin") {
		a.fail(c, 404, "题单不存在")
		return
	}
	// 仅团队可见的题单只给成员看；团队主动公开的，谁都能看
	if pub == 0 {
		var owner int64
		_ = a.db.QueryRow(`SELECT owner_team_id FROM training_lists WHERE id = ?`, id).Scan(&owner)
		if owner != 0 && a.teamAccess(owner, u) == "" {
			a.fail(c, 404, "题单不存在")
			return
		}
	}
	t, err := a.loadTraining(id)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	items, err := a.trainingItemsFor(id, u)
	if err != nil {
		a.fail(c, 500, "查询题目失败")
		return
	}
	t.Solved = 0
	for _, it := range items {
		if it.MyStatus == "solved" {
			t.Solved++
		}
	}
	a.ok(c, gin.H{"list": t, "items": items})
}

/* --------------------------- 后台 --------------------------- */

func (a *API) adminTrainingList(c *gin.Context) {
	list, err := a.trainingListAll(0, false)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	a.ok(c, list)
}

type trainingReq struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Intro    string `json:"intro"`
	Accent   string `json:"accent"`
	Sort     int    `json:"sort"`
	IsPublic *bool  `json:"isPublic"`
}

// listVisibility 把 is_public + 归属翻译成人能读的两种状态
func listVisibility(ownerTeamID int64, isPublic bool) string {
	if ownerTeamID == 0 {
		if isPublic {
			return "public"
		}
		return "hidden"
	}
	if isPublic {
		return "public" // 团队公开：出现在题单广场，谁都能看
	}
	return "team" // 仅团队可见
}

func validSlug(s string) bool {
	if len(s) < 2 || len(s) > 40 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func (a *API) adminTrainingCreate(c *gin.Context) {
	var req trainingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	req.Slug = strings.TrimSpace(req.Slug)
	req.Title = strings.TrimSpace(req.Title)
	if !validSlug(req.Slug) {
		a.fail(c, 400, "标识只能用小写字母、数字、- 或 _，2-40 位（会出现在网址里）")
		return
	}
	if req.Title == "" {
		a.fail(c, 400, "标题不能为空")
		return
	}
	accent := strings.TrimSpace(req.Accent)
	if accent == "" {
		accent = "#0f8a58"
	}
	pub := 1
	if req.IsPublic != nil && !*req.IsPublic {
		pub = 0
	}
	res, err := a.db.Exec(`INSERT INTO training_lists(slug, title, intro, accent, sort, is_public, created_at)
		VALUES(?,?,?,?,?,?,?)`, req.Slug, req.Title, strings.TrimSpace(req.Intro), accent, req.Sort, pub, nowString())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			a.fail(c, 400, "这个标识已经被占用了")
			return
		}
		a.fail(c, 500, "创建失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	t, _ := a.loadTraining(id)
	a.ok(c, t)
}

func (a *API) adminTrainingUpdate(c *gin.Context) {
	id := atoi64(c.Param("id"))
	cur, err := a.loadTraining(id)
	if err != nil {
		a.fail(c, 404, "题单不存在")
		return
	}
	var req trainingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = cur.Slug
	}
	if !validSlug(slug) {
		a.fail(c, 400, "标识只能用小写字母、数字、- 或 _，2-40 位")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = cur.Title
	}
	accent := strings.TrimSpace(req.Accent)
	if accent == "" {
		accent = cur.Accent
	}
	pub := 1
	if req.IsPublic != nil {
		if *req.IsPublic {
			pub = 1
		} else {
			pub = 0
		}
	} else if !cur.IsPublic {
		pub = 0
	}
	if _, err := a.db.Exec(`UPDATE training_lists SET slug = ?, title = ?, intro = ?, accent = ?, sort = ?, is_public = ?
		WHERE id = ?`, slug, title, strings.TrimSpace(req.Intro), accent, req.Sort, pub, id); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			a.fail(c, 400, "这个标识已经被占用了")
			return
		}
		a.fail(c, 500, "保存失败")
		return
	}
	t, _ := a.loadTraining(id)
	a.ok(c, t)
}

func (a *API) adminTrainingDelete(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM training_lists WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, true)
}

type trainingItemsReq struct {
	Items []struct {
		ProblemID int64  `json:"problemId"`
		DisplayID string `json:"displayId"`
		Note      string `json:"note"`
	} `json:"items"`
}

// adminTrainingItems PUT /admin/training/:id/items —— 整体替换顺序与备注
func (a *API) adminTrainingItems(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.loadTraining(id); err != nil {
		a.fail(c, 404, "题单不存在")
		return
	}
	var req trainingItemsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	if _, err := tx.Exec(`DELETE FROM training_items WHERE list_id = ?`, id); err != nil {
		_ = tx.Rollback()
		a.fail(c, 500, "保存失败")
		return
	}
	seen := map[int64]bool{}
	idx := 0
	for _, it := range req.Items {
		pid := it.ProblemID
		if pid == 0 && strings.TrimSpace(it.DisplayID) != "" {
			_ = tx.QueryRow(`SELECT id FROM problems WHERE display_id = ?`, strings.TrimSpace(it.DisplayID)).Scan(&pid)
		}
		if pid == 0 || seen[pid] {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM problems WHERE id = ?`, pid).Scan(&exists); err != nil || exists == 0 {
			continue
		}
		seen[pid] = true
		if _, err := tx.Exec(`INSERT INTO training_items(list_id, problem_id, idx, note) VALUES(?,?,?,?)`,
			id, pid, idx, strings.TrimSpace(it.Note)); err != nil {
			_ = tx.Rollback()
			a.fail(c, 500, "保存失败")
			return
		}
		idx++
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	items, _ := a.trainingItemsOf(id, 0)
	a.ok(c, gin.H{"total": len(items)})
}
