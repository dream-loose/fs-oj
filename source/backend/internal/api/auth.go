package api

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)

// allDigitsRe 纯数字的用户名一律拒绝：那串数字是 UID 的地盘，混在一起就分不清谁是谁
var allDigitsRe = regexp.MustCompile(`^[0-9]+$`)

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (a *API) login(c *gin.Context) {
	// 同一 IP 每分钟最多 15 次登录尝试，防撞库
	if ok, _ := a.limiter.allow("login:"+c.ClientIP(), 15, time.Minute); !ok {
		a.fail(c, 429, "登录尝试过于频繁，请一分钟后再试")
		return
	}
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请填写用户名和密码")
		return
	}
	row := a.db.QueryRow(`SELECT id, username, nickname, email, avatar_url, bio, role,
		solved_count, submit_count, accept_count, rating, max_rating, is_banned, is_super, created_at, password_hash, cheat_mark
		FROM users WHERE username = ?`, strings.TrimSpace(req.Username))
	u, err := scanUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.fail(c, 401, "用户名或密码错误")
			return
		}
		a.fail(c, 500, "登录失败："+err.Error())
		return
	}
	if !checkPassword(u.PasswordHash, req.Password) {
		a.fail(c, 401, "用户名或密码错误")
		return
	}
	if u.IsBanned {
		a.fail(c, 403, "该账号已被封禁")
		return
	}
	token, err := a.signToken(u)
	if err != nil {
		a.fail(c, 500, "签发令牌失败")
		return
	}
	a.ok(c, gin.H{"token": token, "user": u})
}

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
}

func (a *API) register(c *gin.Context) {
	// 同一 IP 10 分钟最多注册 5 个账号
	if ok, _ := a.limiter.allow("register:"+c.ClientIP(), 5, 10*time.Minute); !ok {
		a.fail(c, 429, "注册太频繁了，请过一会儿再试")
		return
	}
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请填写用户名和密码")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if !usernameRe.MatchString(req.Username) {
		a.fail(c, 400, "用户名需为 3-20 位字母、数字或下划线")
		return
	}
	if allDigitsRe.MatchString(req.Username) {
		a.fail(c, 400, "用户名不能全是数字（纯数字是 UID，不能拿来当用户名）")
		return
	}
	if len(req.Password) < 6 {
		a.fail(c, 400, "密码至少 6 位")
		return
	}

	var exists int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, req.Username).Scan(&exists)
	if exists > 0 {
		a.fail(c, 400, "用户名已存在")
		return
	}

	// 用户编号从 1 开始递增分配，展示成 6 位（000001 ~ 999999），分满就不再开新号
	var maxID int64
	_ = a.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM users`).Scan(&maxID)
	if maxID >= 999999 {
		a.fail(c, 403, "用户编号已经用完（999999），无法再注册")
		return
	}

	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = req.Username
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		a.fail(c, 500, "密码处理失败")
		return
	}

	res, err := a.db.Exec(`INSERT INTO users(username, password_hash, nickname, email, role, rating, max_rating, created_at)
		VALUES(?,?,?,?, 'user', 0, 0, ?)`, req.Username, hash, nickname, strings.TrimSpace(req.Email), store.Now())
	if err != nil {
		a.fail(c, 500, "注册失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	u, err := a.loadUserByID(id)
	if err != nil {
		a.fail(c, 500, "注册后读取用户失败")
		return
	}
	token, err := a.signToken(u)
	if err != nil {
		a.fail(c, 500, "签发令牌失败")
		return
	}
	a.ok(c, gin.H{"token": token, "user": u})
}

func (a *API) logout(c *gin.Context) {
	// JWT 无状态，前端清掉本地 token 即可
	a.ok(c, true)
}

func (a *API) me(c *gin.Context) {
	u := a.currentUser(c)
	a.ok(c, u)
}

type changePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

func (a *API) changePassword(c *gin.Context) {
	u := a.currentUser(c)
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数不完整")
		return
	}
	if len(req.NewPassword) < 6 {
		a.fail(c, 400, "新密码至少 6 位")
		return
	}
	if !checkPassword(u.PasswordHash, req.OldPassword) {
		a.fail(c, 400, "原密码不正确")
		return
	}
	hash, err := hashPassword(req.NewPassword)
	if err != nil {
		a.fail(c, 500, "密码处理失败")
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, u.ID); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	a.ok(c, true)
}

type updateMeReq struct {
	Nickname *string `json:"nickname"`
	Bio      *string `json:"bio"`
	Email    *string `json:"email"`
}

func (a *API) updateMe(c *gin.Context) {
	u := a.currentUser(c)
	var req updateMeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}

	sets := make([]string, 0, 3)
	args := make([]any, 0, 4)
	if req.Nickname != nil {
		if strings.TrimSpace(*req.Nickname) == "" {
			a.fail(c, 400, "昵称不能为空")
			return
		}
		sets = append(sets, "nickname = ?")
		args = append(args, strings.TrimSpace(*req.Nickname))
	}
	if req.Bio != nil {
		sets = append(sets, "bio = ?")
		args = append(args, *req.Bio)
	}
	if req.Email != nil {
		sets = append(sets, "email = ?")
		args = append(args, strings.TrimSpace(*req.Email))
	}
	if len(sets) == 0 {
		a.ok(c, u)
		return
	}
	args = append(args, u.ID)
	if _, err := a.db.Exec(`UPDATE users SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	fresh, err := a.loadUserByID(u.ID)
	if err != nil {
		a.fail(c, 500, "读取失败")
		return
	}
	a.ok(c, fresh)
}

func (a *API) userProfile(c *gin.Context) {
	// 用户名或 UID 都能定位到人：/u/FSOJ 和 /u/000001 是同一个页面
	u, err := a.resolveUserRef(c.Param("username"))
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	a.ok(c, u)
}

// userStats 个人主页的统计：难度分布、判题结果分布、最近提交
func (a *API) userStats(c *gin.Context) {
	u, err := a.resolveUserRef(c.Param("username"))
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}

	type diffRow struct {
		Difficulty int `json:"difficulty"`
		Total      int `json:"total"`
		Solved     int `json:"solved"`
	}
	// 难度分布两条聚合查询搞定，不再 8 个难度 × 2 条查询
	totals := map[int]int{}
	if trows, err := a.db.Query(`SELECT difficulty, COUNT(*) FROM problems WHERE is_public = 1 GROUP BY difficulty`); err == nil {
		for trows.Next() {
			var d, n int
			if trows.Scan(&d, &n) == nil {
				totals[d] = n
			}
		}
		trows.Close()
	}
	solveds := map[int]int{}
	if srows, err := a.db.Query(`SELECT p.difficulty, COUNT(DISTINCT s.problem_id)
		FROM submissions s JOIN problems p ON p.id = s.problem_id
		WHERE s.user_id = ? AND s.verdict = 'AC' GROUP BY p.difficulty`, u.ID); err == nil {
		for srows.Next() {
			var d, n int
			if srows.Scan(&d, &n) == nil {
				solveds[d] = n
			}
		}
		srows.Close()
	}
	byDifficulty := make([]diffRow, 0, 8)
	for d := 1; d <= 8; d++ {
		byDifficulty = append(byDifficulty, diffRow{Difficulty: d, Total: totals[d], Solved: solveds[d]})
	}

	verdictCount := map[string]int{}
	rows, err := a.db.Query(`SELECT verdict, COUNT(*) FROM submissions WHERE user_id = ? GROUP BY verdict`, u.ID)
	if err == nil {
		for rows.Next() {
			var v string
			var n int
			if err := rows.Scan(&v, &n); err == nil {
				verdictCount[v] = n
			}
		}
		rows.Close()
	}

	acceptRate := 0.0
	if u.SubmitCount > 0 {
		acceptRate = float64(u.AcceptCount) / float64(u.SubmitCount)
	}

	recent, _ := a.listSubmissions(c, map[string]any{"userId": u.ID}, 1, 8, false)

	a.ok(c, gin.H{
		"solvedCount":  u.SolvedCount,
		"submitCount":  u.SubmitCount,
		"acceptCount":  u.AcceptCount,
		"acceptRate":   acceptRate,
		"byDifficulty": byDifficulty,
		"verdictCount": verdictCount,
		"recent":       recent,
	})
}

func (a *API) userSubmissions(c *gin.Context) {
	u, err := a.resolveUserRef(c.Param("username"))
	if err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	page, pageSize, _ := pagination(c, 20)
	list, total := a.listSubmissions(c, map[string]any{"userId": u.ID}, page, pageSize, false)
	a.paged(c, list, total, page, pageSize)
}

var _ = model.User{}
