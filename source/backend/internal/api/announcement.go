package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

const announcementColumns = `n.id, n.title, n.content, n.level, n.is_pinned, n.is_visible,
	n.author_id, COALESCE(u.nickname, u.username, '管理员'), n.created_at, n.updated_at`

func scanAnnouncement(s problemScanner) (*model.Announcement, error) {
	x := &model.Announcement{}
	var pinned, visible int
	var authorID sql.NullInt64
	if err := s.Scan(&x.ID, &x.Title, &x.Content, &x.Level, &pinned, &visible,
		&authorID, &x.Author, &x.CreatedAt, &x.UpdatedAt); err != nil {
		return nil, err
	}
	x.IsPinned = pinned == 1
	x.IsVisible = visible == 1
	x.AuthorID = authorID.Int64
	return x, nil
}

// GET /announcements  首页右栏公告（只看可见的）
func (a *API) announcementList(c *gin.Context) {
	limit := atoiDefault(c.Query("limit"), 5)
	if limit < 1 || limit > 50 {
		limit = 5
	}
	rows, err := a.db.Query(`SELECT `+announcementColumns+`
		FROM announcements n LEFT JOIN users u ON u.id = n.author_id
		WHERE n.is_visible = 1
		ORDER BY n.is_pinned DESC, n.created_at DESC, n.id DESC LIMIT ?`, limit)
	if err != nil {
		a.fail(c, 500, "读取公告失败")
		return
	}
	defer rows.Close()

	list := make([]model.Announcement, 0, limit)
	for rows.Next() {
		x, err := scanAnnouncement(rows)
		if err == nil {
			list = append(list, *x)
		}
	}
	a.ok(c, list)
}

// GET /admin/announcements  后台：全部公告（含隐藏）
func (a *API) adminAnnouncementList(c *gin.Context) {
	rows, err := a.db.Query(`SELECT ` + announcementColumns + `
		FROM announcements n LEFT JOIN users u ON u.id = n.author_id
		ORDER BY n.is_pinned DESC, n.created_at DESC, n.id DESC`)
	if err != nil {
		a.fail(c, 500, "读取公告失败")
		return
	}
	defer rows.Close()

	list := make([]model.Announcement, 0, 16)
	for rows.Next() {
		x, err := scanAnnouncement(rows)
		if err == nil {
			list = append(list, *x)
		}
	}
	a.ok(c, list)
}

type announcementReq struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	Level     string `json:"level"`
	IsPinned  bool   `json:"isPinned"`
	IsVisible *bool  `json:"isVisible"`
}

func (r *announcementReq) normalize() (string, string, string, error) {
	title := strings.TrimSpace(r.Title)
	if title == "" {
		return "", "", "", errMsg("公告标题不能为空")
	}
	if len([]rune(title)) > 80 {
		return "", "", "", errMsg("标题最多 80 个字")
	}
	level := r.Level
	if level != "info" && level != "tip" && level != "warn" {
		level = "info"
	}
	return title, r.Content, level, nil
}

type errMsg string

func (e errMsg) Error() string { return string(e) }

// POST /admin/announcements
func (a *API) adminCreateAnnouncement(c *gin.Context) {
	u := a.currentUser(c)
	var req announcementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请求格式不对")
		return
	}
	title, content, level, err := req.normalize()
	if err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	visible := 1
	if req.IsVisible != nil && !*req.IsVisible {
		visible = 0
	}
	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO announcements(title, content, level, is_pinned, is_visible, author_id, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?)`, title, content, level, boolInt(req.IsPinned), visible, u.ID, now, now)
	if err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	a.ok(c, a.loadAnnouncement(id))
}

// PUT /admin/announcements/:id
func (a *API) adminUpdateAnnouncement(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if id <= 0 {
		a.fail(c, 400, "公告不存在")
		return
	}
	var req announcementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请求格式不对")
		return
	}
	title, content, level, err := req.normalize()
	if err != nil {
		a.fail(c, 400, err.Error())
		return
	}
	visible := 1
	if req.IsVisible != nil && !*req.IsVisible {
		visible = 0
	}
	res, err := a.db.Exec(`UPDATE announcements SET title = ?, content = ?, level = ?, is_pinned = ?, is_visible = ?, updated_at = ?
		WHERE id = ?`, title, content, level, boolInt(req.IsPinned), visible, store.Now(), id)
	if err != nil {
		a.fail(c, 500, "保存失败："+err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		a.fail(c, 404, "公告不存在")
		return
	}
	a.ok(c, a.loadAnnouncement(id))
}

// DELETE /admin/announcements/:id
func (a *API) adminDeleteAnnouncement(c *gin.Context) {
	id := atoi64(c.Param("id"))
	if _, err := a.db.Exec(`DELETE FROM announcements WHERE id = ?`, id); err != nil {
		a.fail(c, 500, "删除失败")
		return
	}
	a.ok(c, gin.H{"deleted": true})
}

func (a *API) loadAnnouncement(id int64) *model.Announcement {
	row := a.db.QueryRow(`SELECT `+announcementColumns+`
		FROM announcements n LEFT JOIN users u ON u.id = n.author_id WHERE n.id = ?`, id)
	x, err := scanAnnouncement(row)
	if err != nil {
		return nil
	}
	return x
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// GET /announcements/:id —— 首页点公告标题进详情（只给可见的）
func (a *API) announcementDetail(c *gin.Context) {
	x, err := scanAnnouncement(a.db.QueryRow(`SELECT `+announcementColumns+`
		FROM announcements n LEFT JOIN users u ON u.id = n.author_id
		WHERE n.id = ? AND n.is_visible = 1`, atoi64(c.Param("id"))))
	if err != nil {
		a.fail(c, 404, "公告不存在或已下线")
		return
	}
	a.ok(c, x)
}
