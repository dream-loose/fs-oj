package api

import (
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

/* ========================= 个人题库 =========================
   个人题：owner_team_id = 0、owner_user_id = 我。
   visibility 可以是 public / private / contest，由本人在编辑页选择。
   个人题只能从"能看到的题"复制进来，避免重复造题面。
============================================================ */

func (a *API) myProblemList(c *gin.Context) {
	u := a.currentUser(c)
	rows, err := a.db.Query(`SELECT `+problemColumns+` FROM problems WHERE owner_user_id = ? ORDER BY id DESC`, u.ID)
	if err != nil {
		a.fail(c, 500, "查询失败")
		return
	}
	defer rows.Close()
	list := make([]any, 0, 16)
	for rows.Next() {
		p, err := scanProblem(rows)
		if err != nil {
			continue
		}
		a.attachTags(p)
		list = append(list, p)
	}
	a.ok(c, list)
}

func (a *API) myProblemCreate(c *gin.Context) {
	u := a.currentUser(c)
	var req problemPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数错误")
		return
	}
	if req.Title == "" {
		a.fail(c, 400, "请填写题目标题")
		return
	}
	vis := req.Visibility
	if vis != "public" && vis != "private" && vis != "contest" {
		vis = "private"
	}
	p, err := a.insertProblem(req, 0, u.ID, vis)
	if err != nil {
		a.fail(c, 500, "创建题目失败："+err.Error())
		return
	}
	a.ok(c, p)
}

// myProblemGuard 校验 :id 是我自己的题，并把它原样当题目 id 复用后台测试点 handler。
func (a *API) myProblemGuard(c *gin.Context) bool {
	u := a.currentUser(c)
	pid := atoi64(c.Param("id"))
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_user_id FROM problems WHERE id = ?`, pid).Scan(&owner); err != nil {
		a.fail(c, 404, "题目不存在")
		return false
	}
	if owner != u.ID && u.Role != "admin" {
		a.fail(c, 403, "这不是你的题目")
		return false
	}
	return true
}

func (a *API) myTestdata(h gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !a.myProblemGuard(c) {
			return
		}
		if v := c.Param("vid"); v != "" {
			c.Params = append(c.Params, gin.Param{Key: "version", Value: v})
		}
		h(c)
	}
}

func (a *API) myProblemUpdate(c *gin.Context) {
	u := a.currentUser(c)
	pid := atoi64(c.Param("id"))
	var owner, ownerTeam int64
	if err := a.db.QueryRow(`SELECT owner_user_id, owner_team_id FROM problems WHERE id = ?`, pid).Scan(&owner, &ownerTeam); err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}
	if owner != u.ID || ownerTeam != 0 {
		a.fail(c, 403, "这不是你的题目")
		return
	}
	// 直接复用后台的字段更新逻辑（:id 已经是题目 id）
	a.adminUpdateProblem(c)
}

func (a *API) myProblemDelete(c *gin.Context) {
	u := a.currentUser(c)
	pid := atoi64(c.Param("id"))
	var owner int64
	if err := a.db.QueryRow(`SELECT owner_user_id FROM problems WHERE id = ?`, pid).Scan(&owner); err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}
	if owner != u.ID {
		a.fail(c, 403, "这不是你的题目")
		return
	}
	var n int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE problem_id = ?`, pid).Scan(&n)
	if n > 0 {
		a.fail(c, 400, fmt.Sprintf("这道题已有 %d 条提交记录，删了会丢数据；建议把可见性改成「仅自己可见」停用", n))
		return
	}
	if _, err := a.db.Exec(`DELETE FROM problems WHERE id = ?`, pid); err != nil {
		a.fail(c, 500, "删除失败："+err.Error())
		return
	}
	a.ok(c, true)
}

// myProblemCopy 把一道看得见的题复制成我的个人题（题面 + 标签 + 最新测试点）。
func (a *API) myProblemCopy(c *gin.Context) {
	u := a.currentUser(c)
	var req struct {
		ProblemID int64 `json:"problemId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProblemID == 0 {
		a.fail(c, 400, "请选择要复制的题目")
		return
	}
	src, err := a.problemByID(req.ProblemID)
	if err != nil {
		a.fail(c, 404, "原题不存在")
		return
	}
	if !a.canSeeProblem(src, u) {
		a.fail(c, 404, "原题不存在")
		return
	}
	samples, _ := jsonMarshalSamples(src)
	now := store.Now()
	res, err := a.db.Exec(`INSERT INTO problems(display_id, title, difficulty, background, description, input_format, output_format, hint,
			samples, time_limit_ms, memory_limit_mb, judge_mode, checker_lang, checker_source, case_count, submit_count, accept_count, is_public, visibility, owner_user_id, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,0,0,0,0,'private',?,?,?)`,
		a.nextDisplayID("U"), src.Title, src.Difficulty, src.Background, src.Description, src.InputFormat, src.OutputFormat, src.Hint,
		samples, src.TimeLimitMs, src.MemoryLimitMb, src.JudgeMode, src.CheckerLang, src.CheckerSource, u.ID, now, now)
	if err != nil {
		a.fail(c, 500, "复制失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()
	_, _ = a.db.Exec(`INSERT INTO problem_tags(problem_id, tag_id) SELECT ?, tag_id FROM problem_tags WHERE problem_id = ?`, id, src.ID)
	if cases, err := a.latestCases(src.ID); err == nil && len(cases) > 0 {
		_, _ = a.storeTestdata(id, cases)
	}
	p, _ := a.problemByID(id)
	a.ok(c, p)
}

// contestPickableList 建赛/改赛时统一校验题目来源。
func (a *API) contestPickableList(c *gin.Context, pids []int64, teamID int64) bool {
	u := a.currentUser(c)
	for _, pid := range pids {
		ok, reason := a.contestPickable(pid, u, teamID)
		if !ok {
			a.fail(c, 400, "题目 #"+fmt.Sprint(pid)+"："+reason+"。比赛只能从个人题库或团队题库出题")
			return false
		}
	}
	return true
}

func jsonMarshalSamples(p *model.Problem) (string, error) {
	b, err := json.Marshal(p.Samples)
	if err != nil || b == nil {
		return "[]", err
	}
	return string(b), err
}
