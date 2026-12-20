package api

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/store"
)

// 学习资料：管理员在后台维护，前台按分类浏览
type learningItem struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Level       string `json:"level"`
	Summary     string `json:"summary"`
	Content     string `json:"content"`
	LinkURL     string `json:"linkUrl"`
	ProblemRefs string `json:"problemRefs"`
	IsVisible   bool   `json:"isVisible"`
	ViewCount   int    `json:"viewCount"`
	AuthorID    int64  `json:"authorId"`
	AuthorName  string `json:"authorName"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

const learningColumns = `id, title, category, level, summary, content, link_url, problem_refs,
	is_visible, view_count, author_id, author_name, created_at, updated_at`

var learningCategories = map[string]bool{
	"basic": true, "algo": true, "ds": true, "math": true, "contest": true, "tool": true, "other": true,
}

var learningLevels = map[string]bool{"easy": true, "medium": true, "hard": true, "expert": true}

func scanLearning(s problemScanner) (*learningItem, error) {
	x := &learningItem{}
	var visible int
	if err := s.Scan(&x.ID, &x.Title, &x.Category, &x.Level, &x.Summary, &x.Content,
		&x.LinkURL, &x.ProblemRefs, &visible, &x.ViewCount, &x.AuthorID, &x.AuthorName,
		&x.CreatedAt, &x.UpdatedAt); err != nil {
		return nil, err
	}
	x.IsVisible = visible == 1
	return x, nil
}

func (a *API) loadLearning(id int64) (*learningItem, error) {
	row := a.db.QueryRow(`SELECT `+learningColumns+` FROM learning_resources WHERE id = ?`, id)
	return scanLearning(row)
}

// GET /learning —— 前台学习资料列表（只给可见的）
func (a *API) learningList(c *gin.Context) {
	category := strings.TrimSpace(c.Query("category"))
	keyword := strings.TrimSpace(c.Query("keyword"))

	sqlText := `SELECT ` + learningColumns + ` FROM learning_resources WHERE is_visible = 1`
	args := []any{}
	if category != "" && learningCategories[category] {
		sqlText += ` AND category = ?`
		args = append(args, category)
	}
	if keyword != "" {
		sqlText += ` AND (title LIKE ? OR summary LIKE ?)`
		like := "%" + keyword + "%"
		args = append(args, like, like)
	}
	// 列表不带正文，省流量
	sqlText = strings.Replace(sqlText, learningColumns, `id, title, category, level, summary, '' AS content, link_url, problem_refs,
		is_visible, view_count, author_id, author_name, created_at, updated_at`, 1)
	sqlText += ` ORDER BY id DESC LIMIT 200`
	rows, err := a.db.Query(sqlText, args...)
	if err != nil {
		a.fail(c, 500, "读取学习资料失败")
		return
	}
	defer rows.Close()

	list := make([]learningItem, 0, 16)
	for rows.Next() {
		x, err := scanLearning(rows)
		if err == nil {
			list = append(list, *x)
		}
	}
	a.ok(c, list)
}

// GET /learning/:id —— 详情，顺带 +1 浏览
func (a *API) learningDetail(c *gin.Context) {
	id := atoi64(c.Param("id"))
	x, err := a.loadLearning(id)
	if err != nil || !x.IsVisible {
		a.fail(c, 404, "资料不存在或已下架")
		return
	}
	_, _ = a.db.Exec(`UPDATE learning_resources SET view_count = view_count + 1 WHERE id = ?`, id)
	x.ViewCount++
	a.ok(c, x)
}

// GET /admin/learning —— 后台全量（含已下架）
func (a *API) adminLearningList(c *gin.Context) {
	rows, err := a.db.Query(`SELECT ` + learningColumns + ` FROM learning_resources ORDER BY id DESC`)
	if err != nil {
		a.fail(c, 500, "读取学习资料失败")
		return
	}
	defer rows.Close()
	list := make([]learningItem, 0, 16)
	for rows.Next() {
		x, err := scanLearning(rows)
		if err == nil {
			list = append(list, *x)
		}
	}
	a.ok(c, list)
}

type learningReq struct {
	Title       string `json:"title"`
	Category    string `json:"category"`
	Level       string `json:"level"`
	Summary     string `json:"summary"`
	Content     string `json:"content"`
	LinkURL     string `json:"linkUrl"`
	ProblemRefs string `json:"problemRefs"`
	IsVisible   *bool  `json:"isVisible"`
}

func (r *learningReq) normalize() error {
	r.Title = strings.TrimSpace(r.Title)
	r.Summary = strings.TrimSpace(r.Summary)
	r.Content = strings.TrimSpace(r.Content)
	r.LinkURL = strings.TrimSpace(r.LinkURL)
	r.ProblemRefs = strings.TrimSpace(r.ProblemRefs)
	if len([]rune(r.Title)) < 2 {
		return errors.New("标题至少 2 个字")
	}
	if r.Category == "" || !learningCategories[r.Category] {
		r.Category = "other"
	}
	if r.Level == "" || !learningLevels[r.Level] {
		r.Level = "easy"
	}
	if r.Content == "" && r.LinkURL == "" {
		return errors.New("正文和外部链接至少要填一个")
	}
	if r.Content == "" {
		r.Content = "资料在外站，点右上角「打开原文」查看。"
	}
	if r.Summary == "" {
		r.Summary = plainSummary(r.Content, 90)
	}
	return nil
}

// 从 Markdown 正文里抽一句人话当摘要，别把 ## 和 ``` 带进去
func plainSummary(md string, n int) string {
	var b strings.Builder
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "|") ||
			strings.HasPrefix(t, "---") || strings.HasPrefix(t, "![") {
			continue
		}
		t = strings.TrimLeft(t, "#>-*+ ")
		for _, pre := range []string{"1.", "2.", "3.", "4.", "5."} {
			if strings.HasPrefix(t, pre) {
				t = strings.TrimSpace(strings.TrimPrefix(t, pre))
			}
		}
		t = strings.NewReplacer("**", "", "`", "", "__", "").Replace(t)
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(t)
		if len([]rune(b.String())) >= n {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "学习资料"
	}
	return firstRunes(out, n)
}

func firstRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

// POST /admin/learning
func (a *API) adminCreateLearning(c *gin.Context) {
	u := a.currentUser(c)
	var req learningReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请求格式不对")
		return
	}
	if err := req.normalize(); err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	visible := 1
	if req.IsVisible != nil && !*req.IsVisible {
		visible = 0
	}
	now := store.Now()
	name := u.Nickname
	if name == "" {
		name = u.Username
	}
	res, err := a.db.Exec(`INSERT INTO learning_resources
		(title, category, level, summary, content, link_url, problem_refs, is_visible, author_id, author_name, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		req.Title, req.Category, req.Level, req.Summary, req.Content, req.LinkURL, req.ProblemRefs,
		visible, u.ID, name, now, now)
	if err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	x, _ := a.loadLearning(id)
	a.ok(c, x)
}

// PUT /admin/learning/:id
func (a *API) adminUpdateLearning(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.loadLearning(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 404, "资料不存在")
			return
		}
		a.fail(c, 500, "读取失败")
		return
	}
	var req learningReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请求格式不对")
		return
	}
	if err := req.normalize(); err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	visible := 1
	if req.IsVisible != nil && !*req.IsVisible {
		visible = 0
	}
	if _, err := a.db.Exec(`UPDATE learning_resources SET
		title=?, category=?, level=?, summary=?, content=?, link_url=?, problem_refs=?, is_visible=?, updated_at=?
		WHERE id = ?`,
		req.Title, req.Category, req.Level, req.Summary, req.Content, req.LinkURL, req.ProblemRefs,
		visible, store.Now(), id); err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	x, _ := a.loadLearning(id)
	a.ok(c, x)
}

// DELETE /admin/learning/:id
func (a *API) adminDeleteLearning(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM learning_resources WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, gin.H{"deleted": true})
}
