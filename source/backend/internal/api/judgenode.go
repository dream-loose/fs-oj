package api

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/judge"
)

// 客户端判题节点接口。认证走独立令牌（OJ_JUDGE_TOKEN），不占用用户 JWT：
// 判题节点是"受信任的机器"，不是某个账号。

func (a *API) judgeNodeAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.cfg.JudgeMode != "client" {
			a.fail(c, http.StatusNotFound, "当前服务端不是客户端判题模式（OJ_JUDGE_MODE 需要设为 client）")
			return
		}
		token := strings.TrimSpace(c.GetHeader("X-Judge-Token"))
		want := strings.TrimSpace(a.cfg.JudgeToken)
		if want == "" || subtle.ConstantTimeCompare([]byte(token), []byte(want)) != 1 {
			a.fail(c, http.StatusUnauthorized, "判题节点令牌不正确")
			return
		}
		c.Next()
	}
}

// judgeNodePing 节点启动时自检用
func (a *API) judgeNodePing(c *gin.Context) {
	var queue, running int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status='pending'`).Scan(&queue)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status='judging'`).Scan(&running)
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"mode":    a.cfg.JudgeMode,
		"queue":   queue,
		"running": running,
	})
}

// judgeNodeClaim 领任务：只下发测试点输入，标准答案留在服务器
func (a *API) judgeNodeClaim(c *gin.Context) {
	var body struct {
		Node string `json:"node"`
	}
	_ = c.ShouldBindJSON(&body)

	task, err := a.engine.ClaimTask(body.Node)
	if err != nil {
		a.fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

// judgeNodeReport 收结果：服务端拿隐藏答案比对后才落库
func (a *API) judgeNodeReport(c *gin.Context) {
	var rep judge.NodeReport
	if err := c.ShouldBindJSON(&rep); err != nil {
		a.fail(c, http.StatusBadRequest, "请求体格式错误: "+err.Error())
		return
	}
	if rep.SubmissionID <= 0 {
		a.fail(c, http.StatusBadRequest, "缺少 submissionId")
		return
	}
	if err := a.engine.SubmitNodeReport(rep); err != nil {
		a.fail(c, http.StatusBadRequest, err.Error())
		return
	}
	a.ok(c, gin.H{"accepted": true})
}
