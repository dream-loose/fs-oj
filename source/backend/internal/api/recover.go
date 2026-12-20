package api

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 密码找回的两条路，密码都由用户自己在页面上输入：
//   1) 安全问题：注册后在「账号设置」里自己设问题与答案，忘了密码答对就能重设
//   2) 重置码：管理员在后台点「生成重置码」，把 8 位码线下给对方，对方自己设新密码
// 管理员全程看不到、也不需要知道新密码。

const resetCodeChars = "23456789abcdefghjkmnpqrstuvwxyz" // 去掉 0/1/o/l/i，好念好抄

// makeResetCode 生成 n 位易读随机码（不是密码，一次性且短有效期）
func makeResetCode(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "resetcode"
	}
	out := make([]byte, n)
	for i, v := range b {
		out[i] = resetCodeChars[int(v)%len(resetCodeChars)]
	}
	return string(out)
}

func hashResetCode(username, code string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(username)) + ":" + strings.TrimSpace(code)))
	return hex.EncodeToString(sum[:])
}

type resetRow struct {
	ID        int64
	UserID    int64
	ExpiresAt string
	Used      int
}

// issueResetCode 给某用户签一个一次性重置码，返回明文码与过期时间
func (a *API) issueResetCode(userID int64, username, kind string, ttl time.Duration) (string, string, error) {
	code := makeResetCode(8)
	expires := time.Now().Add(ttl).Format("2006-01-02T15:04:05.000Z07:00")
	// 同一个用户之前的未用码作废，避免手里攒一堆
	_, _ = a.db.Exec(`UPDATE password_resets SET used = 1 WHERE user_id = ? AND used = 0`, userID)
	_, err := a.db.Exec(`INSERT INTO password_resets(user_id, code_hash, kind, expires_at, used, created_at)
		VALUES(?,?,?,?,0,?)`, userID, hashResetCode(username, code), kind, expires, nowString())
	if err != nil {
		return "", "", err
	}
	return code, expires, nil
}

/* ------------------------------------------------------------------ */
/* 1) 忘记密码：取安全问题                                             */
/* ------------------------------------------------------------------ */

func (a *API) forgotQuestion(c *gin.Context) {
	if ok, _ := a.limiter.allow("forgot:"+c.ClientIP(), 10, 10*time.Minute); !ok {
		a.fail(c, 429, "尝试次数太多，请过几分钟再试")
		return
	}
	username := strings.TrimSpace(c.Query("username"))
	if username == "" {
		a.fail(c, 400, "请填写用户名")
		return
	}
	var id int64
	var question string
	var banned int
	err := a.db.QueryRow(`SELECT id, security_question, is_banned FROM users WHERE username = ?`, username).
		Scan(&id, &question, &banned)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 404, "没有这个用户名")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	if banned == 1 {
		a.fail(c, 403, "该账号已被封禁")
		return
	}
	if strings.TrimSpace(question) == "" {
		a.fail(c, 400, "这个账号还没设置安全问题，请让管理员在后台生成一个重置码")
		return
	}
	a.ok(c, gin.H{"username": username, "question": question})
}

/* ------------------------------------------------------------------ */
/* 2) 忘记密码：回答安全问题 → 换一个一次性重置码                       */
/* ------------------------------------------------------------------ */

type forgotVerifyReq struct {
	Username string `json:"username" binding:"required"`
	Answer   string `json:"answer" binding:"required"`
}

func (a *API) forgotVerify(c *gin.Context) {
	if ok, _ := a.limiter.allow("forgot-verify:"+c.ClientIP(), 10, 10*time.Minute); !ok {
		a.fail(c, 429, "尝试次数太多，请过几分钟再试")
		return
	}
	var req forgotVerifyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "请填写答案")
		return
	}
	req.Username = strings.TrimSpace(req.Username)

	var id int64
	var answerHash string
	err := a.db.QueryRow(`SELECT id, security_answer FROM users WHERE username = ?`, req.Username).
		Scan(&id, &answerHash)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 404, "没有这个用户名")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	if answerHash == "" {
		a.fail(c, 400, "这个账号还没设置安全问题")
		return
	}
	if !checkPassword(answerHash, normalizeAnswer(req.Answer)) {
		a.fail(c, 400, "答案不正确")
		return
	}
	code, expires, err := a.issueResetCode(id, req.Username, "question", 10*time.Minute)
	if err != nil {
		a.fail(c, 500, "生成重置凭证失败")
		return
	}
	a.ok(c, gin.H{"code": code, "expiresAt": expires})
}

// normalizeAnswer 安全问题答案不区分大小写与首尾空格
func normalizeAnswer(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

/* ------------------------------------------------------------------ */
/* 3) 用重置码设置新密码（用户自己填，管理员不接触）                     */
/* ------------------------------------------------------------------ */

type forgotResetReq struct {
	Username    string `json:"username" binding:"required"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

func (a *API) forgotReset(c *gin.Context) {
	if ok, _ := a.limiter.allow("forgot-reset:"+c.ClientIP(), 12, 10*time.Minute); !ok {
		a.fail(c, 429, "尝试次数太多，请过几分钟再试")
		return
	}
	var req forgotResetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数不完整")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Code = strings.TrimSpace(req.Code)
	req.NewPassword = strings.TrimSpace(req.NewPassword)
	if len(req.NewPassword) < 6 {
		a.fail(c, 400, "新密码至少 6 位")
		return
	}

	var id int64
	var banned int
	err := a.db.QueryRow(`SELECT id, is_banned FROM users WHERE username = ?`, req.Username).Scan(&id, &banned)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 404, "没有这个用户名")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	if banned == 1 {
		a.fail(c, 403, "该账号已被封禁")
		return
	}

	var rid int64
	var expiresAt string
	err = a.db.QueryRow(`SELECT id, expires_at FROM password_resets
		WHERE user_id = ? AND code_hash = ? AND used = 0 ORDER BY id DESC LIMIT 1`,
		id, hashResetCode(req.Username, req.Code)).Scan(&rid, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		a.fail(c, 400, "重置码不正确或已经用过")
		return
	}
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	if exp, perr := time.Parse(time.RFC3339, expiresAt); perr == nil && time.Now().After(exp) {
		a.fail(c, 400, "重置码已过期，请重新获取")
		return
	}

	hash, err := hashPassword(req.NewPassword)
	if err != nil {
		a.fail(c, 500, "密码处理失败")
		return
	}
	tx, err := a.db.Begin()
	if err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	if _, err := tx.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id); err != nil {
		_ = tx.Rollback()
		a.fail(c, 500, "保存失败")
		return
	}
	// 这个码以及同用户其它未用码一起作废
	if _, err := tx.Exec(`UPDATE password_resets SET used = 1 WHERE user_id = ? AND used = 0`, id); err != nil {
		_ = tx.Rollback()
		a.fail(c, 500, "保存失败")
		return
	}
	if err := tx.Commit(); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}

	// 直接登录，省一步
	u, err := a.loadUserByID(id)
	if err != nil {
		a.ok(c, gin.H{"reset": true})
		return
	}
	token, terr := a.signToken(u)
	if terr != nil {
		a.ok(c, gin.H{"reset": true})
		return
	}
	a.ok(c, gin.H{"reset": true, "token": token, "user": u})
}

/* ------------------------------------------------------------------ */
/* 4) 设置 / 更新自己的安全问题（登录后）                              */
/* ------------------------------------------------------------------ */

type securityReq struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func (a *API) getSecurity(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	var q string
	_ = a.db.QueryRow(`SELECT security_question FROM users WHERE id = ?`, u.ID).Scan(&q)
	a.ok(c, gin.H{"question": q, "hasAnswer": strings.TrimSpace(q) != ""})
}

func (a *API) setSecurity(c *gin.Context) {
	u := a.currentUser(c)
	if u == nil {
		a.fail(c, 401, "请先登录")
		return
	}
	var req securityReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	req.Answer = normalizeAnswer(req.Answer)
	if len([]rune(req.Question)) < 4 || len([]rune(req.Question)) > 60 {
		a.fail(c, 400, "问题请写 4-60 个字")
		return
	}
	if len([]rune(req.Answer)) < 2 || len([]rune(req.Answer)) > 60 {
		a.fail(c, 400, "答案请写 2-60 个字")
		return
	}
	hash, err := hashPassword(req.Answer)
	if err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	if _, err := a.db.Exec(`UPDATE users SET security_question = ?, security_answer = ? WHERE id = ?`,
		req.Question, hash, u.ID); err != nil {
		a.fail(c, 500, "保存失败")
		return
	}
	a.ok(c, gin.H{"question": req.Question, "hasAnswer": true})
}

/* ------------------------------------------------------------------ */
/* 5) 管理员：生成一次性重置码（不设置密码）                            */
/* ------------------------------------------------------------------ */

func (a *API) adminResetCode(c *gin.Context) {
	id := atoi64(c.Param("id"))
	var username string
	if err := a.db.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&username); err != nil {
		a.fail(c, 404, "用户不存在")
		return
	}
	code, expires, err := a.issueResetCode(id, username, "admin", 30*time.Minute)
	if err != nil {
		a.fail(c, 500, "生成失败")
		return
	}
	a.ok(c, gin.H{"username": username, "code": code, "expiresAt": expires, "minutes": 30})
}
