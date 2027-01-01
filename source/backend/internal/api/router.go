package api

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/config"
	"fs-oj/backend/internal/judge"
)

func NewRouter(cfg *config.Config, db *sql.DB, engine *judge.Engine) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), cors(cfg.AllowOrigins))

	a := &API{db: db, cfg: cfg, engine: engine, limiter: newRateLimiter()}
	go func() {
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		for range t.C {
			a.limiter.gc()
		}
	}()

	// 上传的图片（头像、题解配图）直接静态访问
	if cfg.UploadDir != "" {
		r.Static("/uploads", cfg.UploadDir)
	}

	v1 := r.Group("/api/v1")
	v1.GET("/health", func(c *gin.Context) { a.ok(c, gin.H{"status": "ok"}) })

	// 客户端判题节点（靠 X-Judge-Token 鉴权，不走登录态）
	node := v1.Group("/judge-node", a.judgeNodeAuth())
	node.GET("/ping", a.judgeNodePing)
	node.POST("/claim", a.judgeNodeClaim)
	node.POST("/report", a.judgeNodeReport)

	// 不需要登录
	v1.POST("/auth/login", a.login)
	v1.POST("/auth/register", a.register)
	v1.GET("/auth/forgot/question", a.forgotQuestion)
	v1.POST("/auth/forgot/verify", a.forgotVerify)
	v1.POST("/auth/forgot/reset", a.forgotReset)
	v1.GET("/tags", a.tagList)
	v1.GET("/stats/overview", a.statsOverview)
	v1.GET("/stats/rank", a.statsRank)
	v1.GET("/announcements", a.announcementList)
	v1.GET("/announcements/:id", a.announcementDetail)
	v1.GET("/admins", a.publicAdminList)
	v1.GET("/learning", a.learningList)
	v1.GET("/learning/:id", a.learningDetail)
	v1.GET("/search", a.globalSearch)

	// 可选登录（能看到 myStatus / liked 等个性化字段）
	opt := v1.Group("", a.OptionalAuth())
	opt.GET("/problems", a.problemList)
	opt.GET("/training", a.trainingList)
	opt.GET("/training/:slug", a.trainingDetail)
	// 训练路径（按考纲分章，逐章解锁）
	opt.GET("/chapters", a.chapterList)
	opt.GET("/chapters/:id", a.chapterDetail)
	opt.GET("/problems/:displayId", a.problemDetail)
	opt.GET("/problems/:displayId/stats", a.problemStats)
	opt.GET("/submissions", a.submissionList)
	opt.GET("/submissions/:id", a.submissionDetail)
	opt.GET("/submissions/:id/status", a.submissionStatus)
	opt.GET("/submissions/:id/stream", a.submissionStream)
	opt.GET("/submissions/:id/cases/:idx", a.submissionCaseDetail)
	opt.GET("/submissions/:id/cases/:idx/download", a.submissionCaseDownload)
	opt.GET("/discussions", a.discussionList)
	opt.GET("/discussions/:id", a.discussionDetail)
	opt.GET("/contests", a.contestList)
	opt.GET("/users/:username/credit", a.creditDetail)
	opt.GET("/users/:username/rating", a.userRating)
	opt.GET("/rating", a.ratingLeaderboard)
	opt.GET("/contests/:id/request-rated", a.contestRequestOf)
	opt.GET("/contests/:id", a.contestDetail)
	opt.GET("/contests/:id/problems", a.contestProblems)
	opt.GET("/contests/:id/scoreboard", a.contestScoreboard)
	opt.GET("/contests/:id/scoreboard/stream", a.contestBoardStream)
	opt.GET("/users/:username", a.userProfile)
	opt.GET("/users/:username/stats", a.userStats)
	opt.GET("/users/:username/submissions", a.userSubmissions)
	opt.GET("/users/:username/calendar", a.userCalendar)

	// 需要登录
	auth := v1.Group("", a.AuthRequired())
	auth.POST("/auth/logout", a.logout)
	auth.GET("/auth/me", a.me)
	auth.PUT("/auth/password", a.changePassword)
	auth.PUT("/users/me", a.updateMe)
	auth.GET("/users/me/security", a.getSecurity)
	auth.PUT("/users/me/security", a.setSecurity)
	auth.POST("/submissions", a.createSubmission)
	auth.POST("/discussions", a.createDiscussion)
	auth.DELETE("/discussions/:id", a.deleteDiscussion)
	auth.POST("/discussions/:id/like", a.toggleDiscussionLike)
	auth.POST("/discussions/:id/view", a.viewDiscussion)
	auth.POST("/discussions/:id/comments", a.createComment)
	auth.POST("/comments/:id/like", a.toggleCommentLike)
	auth.POST("/contests/:id/register", a.contestRegister)
	auth.POST("/contests/:id/request-rated", a.requestRatedContest)
	// 工单
	auth.POST("/tickets", a.createTicket)
	auth.GET("/tickets/mine", a.myTickets)
	auth.GET("/tickets/:id", a.ticketDetail)
	auth.POST("/tickets/:id/close", a.closeTicket)
	auth.POST("/problems/:displayId/favorite", a.toggleFavorite)
	auth.GET("/users/me/favorites", a.myFavorites)
	auth.POST("/users/me/avatar", a.uploadAvatar)
	auth.POST("/uploads/image", a.uploadImage)
	auth.POST("/uploads/video", a.uploadVideo)
	// 团队
	auth.GET("/teams", a.teamList)
	auth.POST("/teams", a.teamCreate)
	auth.POST("/teams/join", a.teamJoin)
	auth.GET("/teams/mine/assignments", a.teamMyAssignments)
	auth.GET("/teams/:id", a.teamDetail)
	auth.PUT("/teams/:id", a.teamUpdate)
	auth.DELETE("/teams/:id", a.teamDelete)
	auth.POST("/teams/:id/leave", a.teamLeave)
	auth.DELETE("/teams/:id/members/:uid", a.teamRemoveMember)
	auth.PUT("/teams/:id/members/:uid", a.teamSetMemberRole)
	auth.POST("/teams/:id/assignments", a.teamAssign)
	auth.DELETE("/teams/:id/assignments/:aid", a.teamDeleteAssign)
	auth.GET("/teams/:id/assignments/:aid", a.teamAssignmentDetail)

	// 团队私有资源：题目 / 题单 / 比赛
	auth.GET("/teams/:id/problems", a.teamProblemList)
	auth.POST("/teams/:id/problems", a.teamProblemCreate)
	auth.POST("/teams/:id/problem-copy", a.teamProblemCopy)
	auth.PUT("/teams/:id/problems/:pid", a.teamProblemUpdate)
	auth.DELETE("/teams/:id/problems/:pid", a.teamProblemDelete)
	auth.GET("/teams/:id/problems/:pid/testdata", a.teamTestdata(guardAdmin, a.adminTestdataList))
	auth.POST("/teams/:id/problems/:pid/testdata", a.teamTestdata(guardAdmin, a.adminUploadTestdata))
	auth.GET("/teams/:id/problems/:pid/testdata/:vid", a.teamTestdata(guardAdmin, a.adminTestdataDetail))
	auth.POST("/teams/:id/problems/:pid/checker", a.teamTestdata(guardAdmin, a.adminUploadChecker))
	auth.POST("/teams/:id/problems/:pid/rejudge", a.teamTestdata(guardAdmin, a.adminRejudgeProblem))

	auth.GET("/teams/:id/training", a.teamTrainingList)
	auth.POST("/teams/:id/training", a.teamTrainingCreate)
	auth.PUT("/teams/:id/training/:tid", a.teamTrainingUpdate)
	auth.DELETE("/teams/:id/training/:tid", a.teamTrainingDelete)
	auth.PUT("/teams/:id/training/:tid/items", a.teamTrainingItems)

	auth.GET("/teams/:id/contests", a.teamContestList)
	auth.POST("/teams/:id/contests", a.teamContestCreate)
	auth.PUT("/teams/:id/contests/:cid", a.teamContestUpdate)
	auth.DELETE("/teams/:id/contests/:cid", a.teamContestDelete)

	// 个人题库
	auth.GET("/me/problems", a.myProblemList)
	auth.POST("/me/problems", a.myProblemCreate)
	auth.POST("/me/problem-copy", a.myProblemCopy)
	auth.PUT("/me/problems/:id", a.myProblemUpdate)
	auth.DELETE("/me/problems/:id", a.myProblemDelete)
	auth.GET("/me/problems/:id/testdata", a.myTestdata(a.adminTestdataList))
	auth.POST("/me/problems/:id/testdata", a.myTestdata(a.adminUploadTestdata))
	auth.GET("/me/problems/:id/testdata/:vid", a.myTestdata(a.adminTestdataDetail))
	auth.POST("/me/problems/:id/checker", a.myTestdata(a.adminUploadChecker))
	auth.POST("/me/problems/:id/rejudge", a.myTestdata(a.adminRejudgeProblem))

	auth.GET("/notifications", a.notificationList)
	auth.GET("/notifications/unread", a.notificationUnread)
	auth.GET("/notifications/detail/:id", a.notificationGet)
	auth.POST("/notifications/read", a.notificationRead)

	// 管理员
	admin := v1.Group("/admin", a.AuthRequired(), a.AdminOnly())
	{
		admin.GET("/training", a.adminTrainingList)
		admin.POST("/training", a.adminTrainingCreate)
		admin.PUT("/training/:id", a.adminTrainingUpdate)
		admin.DELETE("/training/:id", a.adminTrainingDelete)
		admin.PUT("/training/:id/items", a.adminTrainingItems)
		// 训练路径管理
		admin.GET("/chapters", a.adminChapterList)
		admin.POST("/chapters", a.adminChapterCreate)
		admin.PUT("/chapter-order", a.adminChapterReorder)
		admin.GET("/chapters/:id", a.adminChapterDetail)
		admin.PUT("/chapters/:id", a.adminChapterUpdate)
		admin.DELETE("/chapters/:id", a.adminChapterDelete)
		admin.PUT("/chapters/:id/problems", a.adminChapterProblems)
		admin.GET("/problems", a.adminProblemList)
		admin.POST("/problems", a.adminCreateProblem)
		admin.PUT("/problems/:id", a.adminUpdateProblem)
		admin.DELETE("/problems/:id", a.adminDeleteProblem)
		admin.GET("/problems/:id/testdata", a.adminTestdataList)
		admin.GET("/problems/:id/testdata/:version", a.adminTestdataDetail)
		admin.POST("/problems/:id/testdata", a.adminUploadTestdata)
		admin.POST("/problems/:id/checker", a.adminUploadChecker)
		admin.POST("/problems/:id/rejudge", a.adminRejudgeProblem)
		admin.GET("/problems/export", a.adminExportProblems)
		admin.POST("/problems/difficulty", a.adminBatchDifficulty)
		admin.POST("/problems/import", a.adminImportProblems)
		admin.POST("/submissions/:id/rejudge", a.adminRejudgeSubmission)

		// 代码查重
		admin.POST("/problems/:id/plagiarism", a.adminPlagiarismScan)
		admin.GET("/plagiarism", a.adminPlagiarismList)
		admin.GET("/plagiarism/:id", a.adminPlagiarismDetail)
		admin.DELETE("/plagiarism/:id", a.adminPlagiarismDelete)

		admin.GET("/tags", a.adminTagList)
		admin.POST("/tags", a.adminCreateTag)
		admin.PUT("/tags/:id", a.adminUpdateTag)
		admin.DELETE("/tags/:id", a.adminDeleteTag)

		admin.GET("/users", a.adminUserList)
		admin.GET("/users/lookup", a.adminUserLookup)
		admin.POST("/contests/:id/settle", a.adminSettleContest)
		admin.GET("/tickets", a.adminTicketList)
		admin.POST("/tickets/:id/claim", a.adminClaimTicket)
		admin.POST("/tickets/:id/handle", a.adminHandleTicket)
		admin.GET("/contest-requests", a.adminContestRequests)
		admin.POST("/contest-requests/:id/review", a.adminReviewContestRequest)
		admin.GET("/users/:id/credit", a.adminUserCredit)
		admin.POST("/achievements", a.adminGrantAchievement)
		admin.PUT("/users/:id/ban", a.adminBanUser)
		admin.PUT("/users/:id/role", a.adminSetRole)
		admin.POST("/users/:id/reset-code", a.adminResetCode)
		admin.POST("/users/:id/cheat-mark", a.adminCheatMark)

		// 题解审核
		admin.GET("/solutions", a.adminSolutionList)
		admin.POST("/solutions/:id/review", a.adminSolutionReview)

		admin.GET("/contests", a.adminContestList)
		admin.POST("/contests", a.adminCreateContest)
		admin.PUT("/contests/:id", a.adminUpdateContest)
		admin.DELETE("/contests/:id", a.adminDeleteContest)

		admin.GET("/judge/health", a.adminJudgeHealth)
		admin.POST("/judge/selfcheck", a.adminJudgeSelfCheck)

		// 站内公告
		admin.POST("/discussions/:id/pin", a.adminPinDiscussion)
		admin.GET("/learning", a.adminLearningList)
		admin.POST("/learning", a.adminCreateLearning)
		admin.PUT("/learning/:id", a.adminUpdateLearning)
		admin.DELETE("/learning/:id", a.adminDeleteLearning)
		admin.GET("/announcements", a.adminAnnouncementList)
		admin.POST("/announcements", a.adminCreateAnnouncement)
		admin.PUT("/announcements/:id", a.adminUpdateAnnouncement)
		admin.DELETE("/announcements/:id", a.adminDeleteAnnouncement)
	}

	// 前端静态文件：web 目录在就直接托管，这样 Windows 上只需要一个 exe，不用装 Node。
	// 找不到对应文件时回退到 index.html，交给前端路由处理（/problems/P1001 这种深链接能直接打开）。
	webDir := cfg.WebDir
	hasWeb := false
	if webDir != "" {
		if st, err := os.Stat(webDir); err == nil && st.IsDir() {
			if _, err := os.Stat(filepath.Join(webDir, "index.html")); err == nil {
				hasWeb = true
			}
		}
	}
	if hasWeb {
		log.Printf("[api] 前端静态目录 %s", webDir)
	} else {
		log.Printf("[api] 没有找到前端目录（%s），只提供接口；用 npm run dev 或 serve.mjs 打开页面", webDir)
	}

	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "接口不存在", "data": nil})
			return
		}
		if !hasWeb || (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) {
			c.String(http.StatusNotFound, "FS OJ API 正在运行，接口前缀 /api/v1")
			return
		}
		// 只认 web 目录里的真实文件；其余一律给 index.html
		rel := filepath.Join(webDir, filepath.Clean("/"+p))
		if st, err := os.Stat(rel); err == nil && !st.IsDir() {
			// 带 hash 的 assets 可以长期缓存；index.html 和图标之类每次都问一下服务器，
			// 否则前端发新版后浏览器还拿旧入口，指到的旧 chunk 在新镜像里已经不存在了。
			if strings.HasPrefix(p, "/assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				c.Header("Cache-Control", "no-cache")
			}
			http.ServeFile(c.Writer, c.Request, rel)
			return
		}
		c.Header("Cache-Control", "no-cache")
		http.ServeFile(c.Writer, c.Request, filepath.Join(webDir, "index.html"))
	})

	return r
}

func cors(allowOrigins string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, o := range strings.Split(allowOrigins, ",") {
		if v := strings.TrimSpace(o); v != "" {
			allowed[v] = true
		}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (allowed[origin] || allowed["*"]) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
