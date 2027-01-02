package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"fs-oj/backend/internal/model"
	"fs-oj/backend/internal/store"
)

// listSubmissions 列表与详情共用：按条件分页查提交，并批量补齐测试点结果
func (a *API) listSubmissions(c *gin.Context, f map[string]any, page, pageSize int, withCode bool) ([]model.Submission, int) {
	where := []string{"1=1"}
	args := []any{}

	add := func(col string, val any) {
		where = append(where, col+" = ?")
		args = append(args, val)
	}
	if v, ok := f["id"]; ok {
		add("s.id", v)
	}
	if v, ok := f["userId"]; ok {
		add("s.user_id", v)
	}
	if v, ok := f["problemId"]; ok {
		add("s.problem_id", v)
	}
	if v, ok := f["contestId"]; ok {
		add("s.contest_id", v)
	}
	if v, ok := f["verdict"]; ok {
		add("s.verdict", v)
	}
	if v, ok := f["language"]; ok {
		add("s.language", v)
	}
	if v, ok := f["status"]; ok {
		add("s.status", v)
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM submissions s WHERE `+cond, args...).Scan(&total); err != nil {
		a.fail(c, 500, "查询提交失败")
		return nil, 0
	}

	// 列表页不传源码正文：单条源码可达 64KB，一页 20 条要白白搬运上 MB 数据
	sourceExpr := `''`
	if withCode {
		sourceExpr = `s.source_code`
	}
	q := `SELECT s.id, s.user_id, u.username, u.nickname, u.role, COALESCE(u.cheat_mark,0), s.problem_id, p.display_id, p.title,
			s.contest_id, s.language, s.status, s.verdict, s.score, s.time_used_ms, s.memory_used_kb,
			s.code_length, ` + sourceExpr + `, s.compile_message, s.total_cases, s.created_at, s.judged_at
		FROM submissions s
		JOIN users u ON u.id = s.user_id
		JOIN problems p ON p.id = s.problem_id
		WHERE ` + cond + ` ORDER BY s.id DESC LIMIT ? OFFSET ?`
	qargs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)

	rows, err := a.db.Query(q, qargs...)
	if err != nil {
		a.fail(c, 500, "查询提交失败："+err.Error())
		return nil, 0
	}
	defer rows.Close()

	list := make([]model.Submission, 0, pageSize)
	ids := make([]any, 0, pageSize)
	for rows.Next() {
		s := model.Submission{}
		var contestID sql.NullInt64
		var judgedAt sql.NullString
		var cheat int
		if err := rows.Scan(&s.ID, &s.UserID, &s.Username, &s.Nickname, &s.AuthorRole, &cheat, &s.ProblemID, &s.ProblemDisplayID, &s.ProblemTitle,
			&contestID, &s.Language, &s.Status, &s.Verdict, &s.Score, &s.TimeUsedMs, &s.MemoryUsedKb,
			&s.CodeLength, &s.SourceCode, &s.CompileMessage, &s.TotalCases, &s.CreatedAt, &judgedAt); err != nil {
			a.fail(c, 500, "读取提交失败")
			return nil, 0
		}
		s.AuthorCheat = cheat == 1
		if contestID.Valid {
			v := contestID.Int64
			s.ContestID = &v
		}
		s.JudgedAt = judgedAt.String
		s.Cases = []model.CaseResult{}
		list = append(list, s)
		ids = append(ids, s.ID)
	}

	if len(ids) > 0 {
		ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
		crows, err := a.db.Query(`SELECT submission_id, idx, verdict, time_ms, memory_kb, score, message, diff_hint
			FROM submission_cases WHERE submission_id IN (`+ph+`) ORDER BY submission_id, idx`, ids...)
		if err == nil {
			index := make(map[int64]int, len(list))
			for i := range list {
				index[list[i].ID] = i
			}
			for crows.Next() {
				var sid int64
				var cr model.CaseResult
				if err := crows.Scan(&sid, &cr.Index, &cr.Verdict, &cr.TimeMs, &cr.MemoryKb, &cr.Score, &cr.Message, &cr.DiffHint); err == nil {
					if i, ok := index[sid]; ok {
						list[i].Cases = append(list[i].Cases, cr)
					}
				}
			}
			crows.Close()
		}
	}
	// 代码可见性：本人、管理员，或「提交过这道题」的人能看源码，其余人只看到评测结果
	me := a.currentUser(c)
	myTouched := map[int64]bool{}
	if me != nil && me.Role != "admin" && len(list) > 0 {
		pids := make([]any, 0, len(list))
		seen := map[int64]bool{}
		for i := range list {
			pid := list[i].ProblemID
			if !seen[pid] {
				seen[pid] = true
				pids = append(pids, pid)
			}
		}
		ph := strings.TrimSuffix(strings.Repeat("?,", len(pids)), ",")
		qargs := append([]any{me.ID}, pids...)
		if rows, err := a.db.Query(`SELECT DISTINCT problem_id FROM submissions WHERE user_id = ? AND problem_id IN (`+ph+`)`, qargs...); err == nil {
			for rows.Next() {
				var pid int64
				if rows.Scan(&pid) == nil {
					myTouched[pid] = true
				}
			}
			rows.Close()
		}
	}
	for i := range list {
		s := &list[i]
		if me != nil && (me.ID == s.UserID || me.Role == "admin" || myTouched[s.ProblemID]) {
			continue
		}
		s.SourceCode = ""
		s.CodeHidden = true
	}

	return list, total
}

type createSubmissionReq struct {
	ProblemID int64  `json:"problemId" binding:"required"`
	Language  string `json:"language"`
	Code      string `json:"code" binding:"required"`
	ContestID *int64 `json:"contestId"`
}

func (a *API) createSubmission(c *gin.Context) {
	u := a.currentUser(c)
	var req createSubmissionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		a.fail(c, 400, "参数不完整")
		return
	}

	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "cpp17"
	}
	switch lang {
	case "cpp", "cpp17", "c++17", "gnu++17":
		lang = "cpp17"
	case "cpp14", "c++14", "gnu++14":
		lang = "cpp14"
	case "cpp20", "c++20", "gnu++20":
		lang = "cpp20"
	default:
		a.fail(c, 400, "当前支持 C++14 / C++17 / C++20")
		return
	}
	code := req.Code
	if len(code) < 10 {
		a.fail(c, 400, "代码过短")
		return
	}
	if len(code) > a.cfg.MaxCodeBytes {
		a.fail(c, 400, "代码长度超出限制（64KB）")
		return
	}

	pb, err := a.problemByID(req.ProblemID)
	if err != nil {
		a.fail(c, 404, "题目不存在")
		return
	}
	if !a.canSeeProblem(pb, u) {
		if pb.Visibility == "contest" {
			a.fail(c, 404, "题目不存在")
			return
		}
		a.fail(c, 403, "题目不可见")
		return
	}
	if l := a.contestLockedFor(req.ProblemID, u); l != nil {
		a.fail(c, 403, "这道题正在「"+l.ContestName+"」比赛中，报名后才能提交")
		return
	}
	caseCount := pb.CaseCount
	if caseCount == 0 {
		a.fail(c, 400, "该题还没有测试数据，暂时无法评测")
		return
	}

	var contestID any
	if req.ContestID != nil && *req.ContestID > 0 {
		var exists int
		if err := a.db.QueryRow(`SELECT COUNT(*) FROM contests WHERE id = ?`, *req.ContestID).Scan(&exists); err != nil || exists == 0 {
			a.fail(c, 404, "比赛不存在")
			return
		}
		contestID = *req.ContestID
	}

	res, err := a.db.Exec(`INSERT INTO submissions(user_id, problem_id, contest_id, language, status, verdict,
			code_length, source_code, total_cases, created_at)
		VALUES(?,?,?,?, 'pending', 'PENDING', ?, ?, ?, ?)`,
		u.ID, req.ProblemID, contestID, lang, len(code), code, caseCount, store.Now())
	if err != nil {
		a.fail(c, 500, "创建提交失败："+err.Error())
		return
	}
	id, _ := res.LastInsertId()

	// 提交数立刻 +1，判题完成后会被聚合查询重算，不会重复累加
	_, _ = a.db.Exec(`UPDATE problems SET submit_count = submit_count + 1 WHERE id = ?`, req.ProblemID)
	_, _ = a.db.Exec(`UPDATE users SET submit_count = submit_count + 1 WHERE id = ?`, u.ID)

	a.engine.Notify()

	a.ok(c, gin.H{"id": id})
}

func (a *API) submissionDetail(c *gin.Context) {
	id := atoi64(c.Param("id"))
	list, _ := a.listSubmissions(c, map[string]any{"id": id}, 1, 1, true)
	if len(list) == 0 {
		// 用主键再查一次（上面按 id 过滤走的是 s.id）
		a.fail(c, 404, "提交不存在")
		return
	}
	sub := list[0]
	if sub.Status == "pending" {
		// 前面还有多少条 pending（含正在判的会先拿到 id，所以这里只数 pending）
		_ = a.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE status IN ('pending','judging') AND id < ?`, sub.ID).Scan(&sub.QueueAhead)
	}
	a.ok(c, sub)
}

func (a *API) submissionStatus(c *gin.Context) {
	id := atoi64(c.Param("id"))

	var s model.Submission
	var finished int
	err := a.db.QueryRow(`SELECT s.id, s.status, s.verdict, s.score, s.time_used_ms, s.memory_used_kb, s.total_cases,
			(SELECT COUNT(*) FROM submission_cases c WHERE c.submission_id = s.id)
		FROM submissions s WHERE s.id = ?`, id).
		Scan(&s.ID, &s.Status, &s.Verdict, &s.Score, &s.TimeUsedMs, &s.MemoryUsedKb, &s.TotalCases, &finished)
	if err != nil {
		a.fail(c, 404, "提交不存在")
		return
	}

	a.ok(c, gin.H{
		"id":            s.ID,
		"status":        s.Status,
		"verdict":       s.Verdict,
		"finishedCases": finished,
		"totalCases":    s.TotalCases,
		"score":         s.Score,
		"timeUsedMs":    s.TimeUsedMs,
		"memoryUsedKb":  s.MemoryUsedKb,
	})
}

func (a *API) submissionList(c *gin.Context) {
	page, pageSize, _ := pagination(c, 20)
	me := a.currentUser(c)
	f := map[string]any{}
	// 维度规则：题目页/比赛页（带 problemId、contestId）看所有人的记录；
	// 侧边栏「评测记录」默认只看自己的，管理员加 scope=all 才看全站。
	publicDim := c.Query("problemId") != "" || c.Query("contestId") != ""
	if v := c.Query("userId"); v != "" {
		uid := atoi64(v)
		if me == nil {
			a.fail(c, 401, "请先登录")
			return
		}
		if me.ID != uid && me.Role != "admin" {
			uid = me.ID
		}
		f["userId"] = uid
	} else if !publicDim {
		if me == nil {
			a.fail(c, 401, "请先登录")
			return
		}
		if me.Role != "admin" || c.Query("scope") != "all" {
			f["userId"] = me.ID
		}
	}
	if v := c.Query("problemId"); v != "" {
		f["problemId"] = atoi64(v)
	}
	if v := c.Query("contestId"); v != "" {
		f["contestId"] = atoi64(v)
	}
	if v := c.Query("verdict"); v != "" {
		f["verdict"] = v
	}
	if v := c.Query("language"); v != "" {
		f["language"] = v
	}
	list, total := a.listSubmissions(c, f, page, pageSize, false)
	a.paged(c, list, total, page, pageSize)
}
