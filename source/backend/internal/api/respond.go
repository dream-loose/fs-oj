package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/config"
	"fs-oj/backend/internal/judge"
	"fs-oj/backend/internal/model"
)

// API 所有 handler 的宿主，集中持有 db / 配置 / 判题引擎
type API struct {
	db      *sql.DB
	cfg     *config.Config
	engine  *judge.Engine
	limiter *rateLimiter

	// 标签列表短缓存：多个页面都会拉 /tags，标签改动很少
	tagMu    sync.Mutex
	tagCache []model.Tag
	tagAt    time.Time
}

func (a *API) respond(data any) gin.H {
	return gin.H{"code": 0, "message": "ok", "data": data}
}

func (a *API) ok(c *gin.Context, data any) {
	c.JSON(http.StatusOK, a.respond(data))
}

// fail 用 HTTP 状态码做业务码，前端读 payload.message 直接展示
func (a *API) fail(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"code": status, "message": message, "data": nil})
}

func (a *API) paged(c *gin.Context, list any, total, page, pageSize int) {
	c.JSON(http.StatusOK, a.respond(gin.H{
		"list":     list,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}))
}

func pagination(c *gin.Context, defSize int) (page, pageSize, offset int) {
	page = atoiDefault(c.Query("page"), 1)
	pageSize = atoiDefault(c.Query("pageSize"), defSize)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defSize
	}
	if pageSize > 1000 {
		pageSize = 1000
	}
	offset = (page - 1) * pageSize
	return
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func atoi64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func (a *API) currentUser(c *gin.Context) *model.User {
	v, exists := c.Get("user")
	if !exists {
		return nil
	}
	u, _ := v.(*model.User)
	return u
}
