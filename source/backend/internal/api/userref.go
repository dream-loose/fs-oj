package api

import (
	"database/sql"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
)

// parseUID 把 "000002"、"2" 这类纯数字的输入解析成用户编号。
// 超过 6 位或含非数字就当作普通用户名，返回 false。
func parseUID(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 6 {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// resolveUserRef 按「用户名」或「UID」找一个人：先当用户名查，查不到再当地编号查。
// 管理员在后台填被处理人时，两种写法都认。
func (a *API) resolveUserRef(ref string) (*model.User, error) {
	ref = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ref), "@"))
	if ref == "" {
		return nil, sql.ErrNoRows
	}
	if u, err := a.userByUsername(ref); err == nil {
		return u, nil
	}
	if id, ok := parseUID(ref); ok {
		return a.userByID(id)
	}
	return nil, sql.ErrNoRows
}

// adminUserLookup 后台填 UID / 用户名时实时确认是谁，避免扣错人。
func (a *API) adminUserLookup(c *gin.Context) {
	u, err := a.resolveUserRef(c.Query("ref"))
	if err != nil {
		a.fail(c, 404, "没找到这个用户")
		return
	}
	a.ok(c, map[string]any{
		"id":       u.ID,
		"username": u.Username,
		"nickname": u.Nickname,
		"role":     u.Role,
	})
}
